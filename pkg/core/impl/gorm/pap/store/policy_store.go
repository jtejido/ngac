package store

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	corestore "github.com/jtejido/ngac/pkg/core/pap/store"
	"gorm.io/gorm"
)

type PolicyStoreOptions struct {
	Repositories    RepositoryBundle
	OperationCodec  ArtifactCodec[any]
	ObligationCodec ArtifactCodec[obligation.Obligation]
}

type GormPolicyStore struct {
	db              *gorm.DB
	tx              *gorm.DB
	txDepth         int
	repositories    RepositoryBundle
	operationCodec  ArtifactCodec[any]
	obligationCodec ArtifactCodec[obligation.Obligation]

	graph        *GormGraphStore
	prohibitions *GormProhibitionsStore
	obligations  *GormObligationsStore
	operations   *GormOperationsStore
}

var _ corestore.PolicyStore = (*GormPolicyStore)(nil)

func NewGormPolicyStore(db *gorm.DB, options PolicyStoreOptions) (*GormPolicyStore, error) {
	if db == nil {
		return nil, exception.NewPMException("gorm db is nil")
	}
	if err := AutoMigrate(db); err != nil {
		return nil, err
	}

	repositories := options.Repositories
	if repositories == nil {
		repositories = NewDefaultRepositoryBundle()
	}

	operationCodec := options.OperationCodec
	if operationCodec == nil {
		codec := NewUnsupportedArtifactCodec[any]("operation")
		operationCodec = codec
	}

	obligationCodec := options.ObligationCodec
	if obligationCodec == nil {
		codec := NewUnsupportedArtifactCodec[obligation.Obligation]("obligation")
		obligationCodec = codec
	}

	store := &GormPolicyStore{
		db:              db,
		repositories:    repositories,
		operationCodec:  operationCodec,
		obligationCodec: obligationCodec,
	}
	store.graph = &GormGraphStore{baseGormStore{policyStore: store}}
	store.prohibitions = &GormProhibitionsStore{baseGormStore{policyStore: store}}
	store.obligations = &GormObligationsStore{baseGormStore{policyStore: store}}
	store.operations = &GormOperationsStore{baseGormStore{policyStore: store}}

	return store, nil
}

func (s *GormPolicyStore) Graph() corestore.GraphStore               { return s.graph }
func (s *GormPolicyStore) Prohibitions() corestore.ProhibitionsStore { return s.prohibitions }
func (s *GormPolicyStore) Obligations() corestore.ObligationsStore   { return s.obligations }
func (s *GormPolicyStore) Operations() corestore.OperationsStore     { return s.operations }

func (s *GormPolicyStore) BeginTx() error {
	if s.tx == nil {
		tx := s.db.Begin()
		if tx.Error != nil {
			return tx.Error
		}
		s.tx = tx
	}
	s.txDepth++
	return nil
}

func (s *GormPolicyStore) Commit() error {
	if s.tx == nil {
		return nil
	}
	if s.txDepth > 1 {
		s.txDepth--
		return nil
	}
	err := s.tx.Commit().Error
	s.tx = nil
	s.txDepth = 0
	return err
}

func (s *GormPolicyStore) Rollback() error {
	if s.tx == nil {
		return nil
	}
	err := s.tx.Rollback().Error
	s.tx = nil
	s.txDepth = 0
	return err
}

func (s *GormPolicyStore) Reset() error {
	db := s.currentDB().Session(&gorm.Session{AllowGlobalUpdate: true})
	for _, model := range []any{
		&ResourceAccessRightsRecord{},
		&OperationRecord{},
		&ObligationRecord{},
		&ProhibitionRecord{},
		&AssociationRecord{},
		&AssignmentRecord{},
		&NodeRecord{},
	} {
		if err := db.Delete(model).Error; err != nil {
			return err
		}
	}
	return nil
}

func (s *GormPolicyStore) Close() error {
	if s.tx != nil {
		if err := s.tx.Rollback().Error; err != nil {
			return err
		}
		s.tx = nil
		s.txDepth = 0
	}

	sqlDB, err := s.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func (s *GormPolicyStore) currentDB() *gorm.DB {
	if s.tx != nil {
		return s.tx
	}
	return s.db
}

type baseGormStore struct {
	policyStore *GormPolicyStore
}

func (s baseGormStore) BeginTx() error  { return s.policyStore.BeginTx() }
func (s baseGormStore) Commit() error   { return s.policyStore.Commit() }
func (s baseGormStore) Rollback() error { return s.policyStore.Rollback() }
func (s baseGormStore) db() *gorm.DB    { return s.policyStore.currentDB() }

func requireCodecFormat(recordFormat string, codecFormat string) error {
	if recordFormat == "" || recordFormat == codecFormat {
		return nil
	}
	return exception.WrapPMException(fmt.Errorf("artifact format %q does not match codec format %q", recordFormat, codecFormat))
}

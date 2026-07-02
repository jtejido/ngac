package pap

import (
	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"gorm.io/gorm"
)

type Options struct {
	StoreOptions gormstore.PolicyStoreOptions
}

type GormPAP struct {
	*corepap.PAP
	Store *gormstore.GormPolicyStore
}

func NewGormPAP(db *gorm.DB, options Options) (*GormPAP, error) {
	store, err := gormstore.NewGormPolicyStore(db, WithDefaultStoreOptions(options.StoreOptions))
	if err != nil {
		return nil, err
	}
	return NewGormPAPWithStore(store)
}

func NewGormPAPWithStore(store *gormstore.GormPolicyStore) (*GormPAP, error) {
	pap, err := corepap.NewPAPWithStore(store)
	if err != nil {
		return nil, err
	}
	return &GormPAP{PAP: pap, Store: store}, nil
}

func (p *GormPAP) CorePAP() *corepap.PAP {
	return p.PAP
}

func (p *GormPAP) Close() error {
	if p == nil || p.Store == nil {
		return nil
	}
	return p.Store.Close()
}

func WithDefaultStoreOptions(options gormstore.PolicyStoreOptions) gormstore.PolicyStoreOptions {
	if options.OperationCodec == nil {
		options.OperationCodec = gormstore.NewRuntimeOperationCodec()
	}
	if options.ObligationCodec == nil {
		options.ObligationCodec = gormstore.NewRuntimeObligationCodec()
	}
	return options
}

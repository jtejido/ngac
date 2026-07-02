package pap

import (
	gormpap "github.com/jtejido/ngac/pkg/core/impl/gorm/pap"
	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	postgresstore "github.com/jtejido/ngac/pkg/core/impl/postgres/pap/store"
)

type Options struct {
	DBConfig     gormstore.Config
	StoreOptions gormstore.PolicyStoreOptions
}

type PostgresPAP struct {
	*gormpap.GormPAP
}

func NewPostgresPAP(dsn string, options Options) (*PostgresPAP, error) {
	db, err := postgresstore.Open(dsn, options.DBConfig)
	if err != nil {
		return nil, err
	}
	gormPAP, err := gormpap.NewGormPAP(db, gormpap.Options{StoreOptions: options.StoreOptions})
	if err != nil {
		return nil, err
	}
	return &PostgresPAP{GormPAP: gormPAP}, nil
}

func NewPostgresPAPWithStore(store *gormstore.GormPolicyStore) (*PostgresPAP, error) {
	gormPAP, err := gormpap.NewGormPAPWithStore(store)
	if err != nil {
		return nil, err
	}
	return &PostgresPAP{GormPAP: gormPAP}, nil
}

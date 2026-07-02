package pap

import (
	gormpap "github.com/jtejido/ngac/pkg/core/impl/gorm/pap"
	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	mysqlstore "github.com/jtejido/ngac/pkg/core/impl/mysql/pap/store"
)

type Options struct {
	DBConfig     gormstore.Config
	StoreOptions gormstore.PolicyStoreOptions
}

type MySQLPAP struct {
	*gormpap.GormPAP
}

func NewMySQLPAP(dsn string, options Options) (*MySQLPAP, error) {
	db, err := mysqlstore.Open(dsn, options.DBConfig)
	if err != nil {
		return nil, err
	}
	gormPAP, err := gormpap.NewGormPAP(db, gormpap.Options{StoreOptions: options.StoreOptions})
	if err != nil {
		return nil, err
	}
	return &MySQLPAP{GormPAP: gormPAP}, nil
}

func NewMySQLPAPWithStore(store *gormstore.GormPolicyStore) (*MySQLPAP, error) {
	gormPAP, err := gormpap.NewGormPAPWithStore(store)
	if err != nil {
		return nil, err
	}
	return &MySQLPAP{GormPAP: gormPAP}, nil
}

package store

import "gorm.io/gorm"

func Open(dialector gorm.Dialector, cfg Config) (*gorm.DB, error) {
	gormCfg := &gorm.Config{
		Logger:                 cfg.Logger,
		NamingStrategy:         cfg.NamingStrategy,
		NowFunc:                cfg.NowFunc,
		PrepareStmt:            cfg.PrepareStmt,
		SkipDefaultTransaction: cfg.SkipDefaultTransaction,
	}

	db, err := gorm.Open(dialector, gormCfg)
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	cfg.apply(sqlDB)

	return db, nil
}

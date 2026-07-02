package store

import (
	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	gormpostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Open(dsn string, cfg gormstore.Config) (*gorm.DB, error) {
	return gormstore.Open(gormpostgres.Open(dsn), cfg)
}

package store

import (
	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	gormmysql "gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Open(dsn string, cfg gormstore.Config) (*gorm.DB, error) {
	return gormstore.Open(gormmysql.Open(dsn), cfg)
}

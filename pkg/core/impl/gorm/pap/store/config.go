package store

import (
	"database/sql"
	"time"

	gormlogger "gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type Config struct {
	Logger                 gormlogger.Interface
	NamingStrategy         schema.Namer
	NowFunc                func() time.Time
	PrepareStmt            bool
	SkipDefaultTransaction bool
	MaxIdleConns           int
	MaxOpenConns           int
	ConnMaxLifetime        time.Duration
}

func (c Config) apply(sqlDB *sql.DB) {
	if c.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(c.MaxIdleConns)
	}
	if c.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(c.MaxOpenConns)
	}
	if c.ConnMaxLifetime > 0 {
		sqlDB.SetConnMaxLifetime(c.ConnMaxLifetime)
	}
}

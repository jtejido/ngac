//go:build integration

package store_test

import (
	"os"
	"testing"

	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	postgresstore "github.com/jtejido/ngac/pkg/core/impl/postgres/pap/store"
	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	"gorm.io/gorm"
)

func TestPostgresGormSchemaIntegration(t *testing.T) {
	testsuite.RunGormSchemaIntegration(t, func(t *testing.T) *gorm.DB {
		dsn := os.Getenv("NGAC_POSTGRES_TEST_DSN")
		if dsn == "" {
			dsn = "host=127.0.0.1 user=ngac password=ngac dbname=ngac_test port=5432 sslmode=disable"
		}

		db, err := postgresstore.Open(dsn, gormstore.Config{})
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		return db
	}, gormstore.NodeRecord{ID: 2001, Name: "postgres-node", Type: "UA", PropertiesJSON: `{"k":"v"}`})
}

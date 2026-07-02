//go:build integration

package store_test

import (
	"os"
	"testing"

	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	mysqlstore "github.com/jtejido/ngac/pkg/core/impl/mysql/pap/store"
	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	"gorm.io/gorm"
)

func TestMySQLGormSchemaIntegration(t *testing.T) {
	testsuite.RunGormSchemaIntegration(t, func(t *testing.T) *gorm.DB {
		dsn := os.Getenv("NGAC_MYSQL_TEST_DSN")
		if dsn == "" {
			dsn = "ngac:ngac@tcp(127.0.0.1:3306)/ngac_test?charset=utf8mb4&parseTime=True&loc=Local"
		}

		db, err := mysqlstore.Open(dsn, gormstore.Config{})
		if err != nil {
			t.Fatalf("Open() error = %v", err)
		}
		return db
	}, gormstore.NodeRecord{ID: 1001, Name: "mysql-node", Type: "OA", PropertiesJSON: `{"k":"v"}`})
}

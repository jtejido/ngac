package testsuite

import (
	"testing"

	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	"gorm.io/gorm"
)

func RunGormSchemaIntegration(t *testing.T, openDB func(*testing.T) *gorm.DB, row gormstore.NodeRecord) {
	t.Helper()

	db := openDB(t)

	if err := gormstore.DropAll(db); err != nil {
		t.Fatalf("DropAll() error = %v", err)
	}
	if err := gormstore.AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate() error = %v", err)
	}

	for _, model := range []any{
		&gormstore.NodeRecord{},
		&gormstore.AssignmentRecord{},
		&gormstore.AssociationRecord{},
		&gormstore.ProhibitionRecord{},
		&gormstore.ObligationRecord{},
		&gormstore.OperationRecord{},
		&gormstore.ResourceAccessRightsRecord{},
	} {
		if !db.Migrator().HasTable(model) {
			t.Fatalf("expected table for %T to exist", model)
		}
	}

	if err := db.Create(&row).Error; err != nil {
		t.Fatalf("Create(NodeRecord) error = %v", err)
	}

	var got gormstore.NodeRecord
	if err := db.First(&got, "id = ?", row.ID).Error; err != nil {
		t.Fatalf("First(NodeRecord) error = %v", err)
	}
	if got.Name != row.Name || got.Type != row.Type || got.PropertiesJSON != row.PropertiesJSON {
		t.Fatalf("round-trip mismatch: got %+v want %+v", got, row)
	}
}

package store

import "gorm.io/gorm"

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&NodeRecord{},
		&AssignmentRecord{},
		&AssociationRecord{},
		&ProhibitionRecord{},
		&ObligationRecord{},
		&OperationRecord{},
		&ResourceAccessRightsRecord{},
	)
}

func DropAll(db *gorm.DB) error {
	return db.Migrator().DropTable(
		&ResourceAccessRightsRecord{},
		&OperationRecord{},
		&ObligationRecord{},
		&ProhibitionRecord{},
		&AssociationRecord{},
		&AssignmentRecord{},
		&NodeRecord{},
	)
}

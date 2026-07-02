package store

import "gorm.io/gorm"

type NodeRepository interface {
	Create(tx *gorm.DB, node NodeRecord) error
	UpdateProperties(tx *gorm.DB, id int64, propertiesJSON string) error
	Delete(tx *gorm.DB, id int64) error
	FindByID(tx *gorm.DB, id int64) (*NodeRecord, error)
	FindByName(tx *gorm.DB, name string) (*NodeRecord, error)
	List(tx *gorm.DB) ([]NodeRecord, error)
	ListByType(tx *gorm.DB, nodeType string) ([]NodeRecord, error)
}

type AssignmentRepository interface {
	Create(tx *gorm.DB, assignment AssignmentRecord) error
	Delete(tx *gorm.DB, startID, endID int64) error
	List(tx *gorm.DB) ([]AssignmentRecord, error)
}

type AssociationRepository interface {
	Upsert(tx *gorm.DB, association AssociationRecord) error
	Delete(tx *gorm.DB, sourceID, targetID int64) error
	List(tx *gorm.DB) ([]AssociationRecord, error)
	ListBySource(tx *gorm.DB, sourceID int64) ([]AssociationRecord, error)
	ListByTarget(tx *gorm.DB, targetID int64) ([]AssociationRecord, error)
}

type ProhibitionRepository interface {
	Create(tx *gorm.DB, prohibition ProhibitionRecord) error
	Delete(tx *gorm.DB, name string) error
	FindByName(tx *gorm.DB, name string) (*ProhibitionRecord, error)
	List(tx *gorm.DB) ([]ProhibitionRecord, error)
	ListBySubject(tx *gorm.DB, subjectKind string, subjectNodeID int64) ([]ProhibitionRecord, error)
	ListByProcess(tx *gorm.DB, process string) ([]ProhibitionRecord, error)
}

type ObligationRepository interface {
	Create(tx *gorm.DB, obligation ObligationRecord) error
	Delete(tx *gorm.DB, name string) error
	FindByName(tx *gorm.DB, name string) (*ObligationRecord, error)
	List(tx *gorm.DB) ([]ObligationRecord, error)
	ListByAuthor(tx *gorm.DB, authorNodeID int64) ([]ObligationRecord, error)
}

type OperationRepository interface {
	UpsertResourceAccessRights(tx *gorm.DB, record ResourceAccessRightsRecord) error
	GetResourceAccessRights(tx *gorm.DB, name string) (*ResourceAccessRightsRecord, error)
	Create(tx *gorm.DB, operation OperationRecord) error
	Delete(tx *gorm.DB, name string) error
	FindByName(tx *gorm.DB, name string) (*OperationRecord, error)
	List(tx *gorm.DB) ([]OperationRecord, error)
}

type RepositoryBundle interface {
	Nodes() NodeRepository
	Assignments() AssignmentRepository
	Associations() AssociationRepository
	Prohibitions() ProhibitionRepository
	Obligations() ObligationRepository
	Operations() OperationRepository
}

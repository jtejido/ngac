package store

import (
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type DefaultRepositoryBundle struct {
	nodes        NodeRepository
	assignments  AssignmentRepository
	associations AssociationRepository
	prohibitions ProhibitionRepository
	obligations  ObligationRepository
	operations   OperationRepository
}

func NewDefaultRepositoryBundle() *DefaultRepositoryBundle {
	return &DefaultRepositoryBundle{
		nodes:        defaultNodeRepository{},
		assignments:  defaultAssignmentRepository{},
		associations: defaultAssociationRepository{},
		prohibitions: defaultProhibitionRepository{},
		obligations:  defaultObligationRepository{},
		operations:   defaultOperationRepository{},
	}
}

func (b *DefaultRepositoryBundle) Nodes() NodeRepository               { return b.nodes }
func (b *DefaultRepositoryBundle) Assignments() AssignmentRepository   { return b.assignments }
func (b *DefaultRepositoryBundle) Associations() AssociationRepository { return b.associations }
func (b *DefaultRepositoryBundle) Prohibitions() ProhibitionRepository { return b.prohibitions }
func (b *DefaultRepositoryBundle) Obligations() ObligationRepository   { return b.obligations }
func (b *DefaultRepositoryBundle) Operations() OperationRepository     { return b.operations }

type defaultNodeRepository struct{}

func (defaultNodeRepository) Create(tx *gorm.DB, record NodeRecord) error {
	return tx.Create(&record).Error
}

func (defaultNodeRepository) UpdateProperties(tx *gorm.DB, id int64, propertiesJSON string) error {
	return tx.Model(&NodeRecord{}).Where("id = ?", id).Update("properties_json", propertiesJSON).Error
}

func (defaultNodeRepository) Delete(tx *gorm.DB, id int64) error {
	return tx.Delete(&NodeRecord{}, "id = ?", id).Error
}

func (defaultNodeRepository) FindByID(tx *gorm.DB, id int64) (*NodeRecord, error) {
	var record NodeRecord
	if err := tx.First(&record, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (defaultNodeRepository) FindByName(tx *gorm.DB, name string) (*NodeRecord, error) {
	var record NodeRecord
	if err := tx.First(&record, "name = ?", name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (defaultNodeRepository) List(tx *gorm.DB) ([]NodeRecord, error) {
	var records []NodeRecord
	return records, tx.Order("id asc").Find(&records).Error
}

func (defaultNodeRepository) ListByType(tx *gorm.DB, nodeType string) ([]NodeRecord, error) {
	var records []NodeRecord
	return records, tx.Where("type = ?", nodeType).Order("id asc").Find(&records).Error
}

type defaultAssignmentRepository struct{}

func (defaultAssignmentRepository) Create(tx *gorm.DB, record AssignmentRecord) error {
	return tx.Create(&record).Error
}

func (defaultAssignmentRepository) Delete(tx *gorm.DB, startID, endID int64) error {
	return tx.Delete(&AssignmentRecord{}, "start_id = ? AND end_id = ?", startID, endID).Error
}

func (defaultAssignmentRepository) List(tx *gorm.DB) ([]AssignmentRecord, error) {
	var records []AssignmentRecord
	return records, tx.Order("start_id asc, end_id asc").Find(&records).Error
}

type defaultAssociationRepository struct{}

func (defaultAssociationRepository) Upsert(tx *gorm.DB, record AssociationRecord) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "source_id"}, {Name: "target_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"access_rights_json"}),
	}).Create(&record).Error
}

func (defaultAssociationRepository) Delete(tx *gorm.DB, sourceID, targetID int64) error {
	return tx.Delete(&AssociationRecord{}, "source_id = ? AND target_id = ?", sourceID, targetID).Error
}

func (defaultAssociationRepository) List(tx *gorm.DB) ([]AssociationRecord, error) {
	var records []AssociationRecord
	return records, tx.Order("source_id asc, target_id asc").Find(&records).Error
}

func (defaultAssociationRepository) ListBySource(tx *gorm.DB, sourceID int64) ([]AssociationRecord, error) {
	var records []AssociationRecord
	return records, tx.Where("source_id = ?", sourceID).Order("target_id asc").Find(&records).Error
}

func (defaultAssociationRepository) ListByTarget(tx *gorm.DB, targetID int64) ([]AssociationRecord, error) {
	var records []AssociationRecord
	return records, tx.Where("target_id = ?", targetID).Order("source_id asc").Find(&records).Error
}

type defaultProhibitionRepository struct{}

func (defaultProhibitionRepository) Create(tx *gorm.DB, record ProhibitionRecord) error {
	return tx.Create(&record).Error
}

func (defaultProhibitionRepository) Delete(tx *gorm.DB, name string) error {
	return tx.Delete(&ProhibitionRecord{}, "name = ?", name).Error
}

func (defaultProhibitionRepository) FindByName(tx *gorm.DB, name string) (*ProhibitionRecord, error) {
	var record ProhibitionRecord
	if err := tx.First(&record, "name = ?", name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (defaultProhibitionRepository) List(tx *gorm.DB) ([]ProhibitionRecord, error) {
	var records []ProhibitionRecord
	return records, tx.Order("name asc").Find(&records).Error
}

func (defaultProhibitionRepository) ListBySubject(tx *gorm.DB, subjectKind string, subjectNodeID int64) ([]ProhibitionRecord, error) {
	var records []ProhibitionRecord
	return records, tx.Where("subject_kind = ? AND subject_node_id = ?", subjectKind, subjectNodeID).Order("name asc").Find(&records).Error
}

func (defaultProhibitionRepository) ListByProcess(tx *gorm.DB, process string) ([]ProhibitionRecord, error) {
	var records []ProhibitionRecord
	return records, tx.Where("process = ?", process).Order("name asc").Find(&records).Error
}

type defaultObligationRepository struct{}

func (defaultObligationRepository) Create(tx *gorm.DB, record ObligationRecord) error {
	return tx.Create(&record).Error
}

func (defaultObligationRepository) Delete(tx *gorm.DB, name string) error {
	return tx.Delete(&ObligationRecord{}, "name = ?", name).Error
}

func (defaultObligationRepository) FindByName(tx *gorm.DB, name string) (*ObligationRecord, error) {
	var record ObligationRecord
	if err := tx.First(&record, "name = ?", name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (defaultObligationRepository) List(tx *gorm.DB) ([]ObligationRecord, error) {
	var records []ObligationRecord
	return records, tx.Order("name asc").Find(&records).Error
}

func (defaultObligationRepository) ListByAuthor(tx *gorm.DB, authorNodeID int64) ([]ObligationRecord, error) {
	var records []ObligationRecord
	return records, tx.Where("author_node_id = ?", authorNodeID).Order("name asc").Find(&records).Error
}

type defaultOperationRepository struct{}

func (defaultOperationRepository) UpsertResourceAccessRights(tx *gorm.DB, record ResourceAccessRightsRecord) error {
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "name"}},
		DoUpdates: clause.AssignmentColumns([]string{"access_rights_json"}),
	}).Create(&record).Error
}

func (defaultOperationRepository) GetResourceAccessRights(tx *gorm.DB, name string) (*ResourceAccessRightsRecord, error) {
	var record ResourceAccessRightsRecord
	if err := tx.First(&record, "name = ?", name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (defaultOperationRepository) Create(tx *gorm.DB, record OperationRecord) error {
	return tx.Create(&record).Error
}

func (defaultOperationRepository) Delete(tx *gorm.DB, name string) error {
	return tx.Delete(&OperationRecord{}, "name = ?", name).Error
}

func (defaultOperationRepository) FindByName(tx *gorm.DB, name string) (*OperationRecord, error) {
	var record OperationRecord
	if err := tx.First(&record, "name = ?", name).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (defaultOperationRepository) List(tx *gorm.DB) ([]OperationRecord, error) {
	var records []OperationRecord
	return records, tx.Order("name asc").Find(&records).Error
}

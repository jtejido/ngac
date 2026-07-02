package store

type NodeRecord struct {
	ID             int64  `gorm:"column:id;primaryKey"`
	Name           string `gorm:"column:name;size:191;not null;uniqueIndex"`
	Type           string `gorm:"column:type;size:32;not null;index"`
	PropertiesJSON string `gorm:"column:properties_json;type:text;not null"`
}

func (NodeRecord) TableName() string { return "pm_nodes" }

type AssignmentRecord struct {
	StartID int64 `gorm:"column:start_id;primaryKey"`
	EndID   int64 `gorm:"column:end_id;primaryKey"`
}

func (AssignmentRecord) TableName() string { return "pm_assignments" }

type AssociationRecord struct {
	SourceID         int64  `gorm:"column:source_id;primaryKey"`
	TargetID         int64  `gorm:"column:target_id;primaryKey"`
	AccessRightsJSON string `gorm:"column:access_rights_json;type:text;not null"`
}

func (AssociationRecord) TableName() string { return "pm_associations" }

type ProhibitionRecord struct {
	Name             string `gorm:"column:name;size:191;primaryKey"`
	SubjectKind      string `gorm:"column:subject_kind;size:32;not null;index"`
	SubjectNodeID    int64  `gorm:"column:subject_node_id;not null;index"`
	Process          string `gorm:"column:process;size:191;index"`
	AccessRightsJSON string `gorm:"column:access_rights_json;type:text;not null"`
	InclusionJSON    string `gorm:"column:inclusion_json;type:text;not null"`
	ExclusionJSON    string `gorm:"column:exclusion_json;type:text;not null"`
	IsConjunctive    bool   `gorm:"column:is_conjunctive;not null"`
}

func (ProhibitionRecord) TableName() string { return "pm_prohibitions" }

type ObligationRecord struct {
	Name           string `gorm:"column:name;size:191;primaryKey"`
	AuthorNodeID   int64  `gorm:"column:author_node_id;not null;index"`
	ArtifactFormat string `gorm:"column:artifact_format;size:64;not null"`
	Data           string `gorm:"column:data;type:text;not null"`
}

func (ObligationRecord) TableName() string { return "pm_obligations" }

type OperationRecord struct {
	Name           string `gorm:"column:name;size:191;primaryKey"`
	ArtifactFormat string `gorm:"column:artifact_format;size:64;not null"`
	Data           string `gorm:"column:data;type:text;not null"`
}

func (OperationRecord) TableName() string { return "pm_operations" }

type ResourceAccessRightsRecord struct {
	Name             string `gorm:"column:name;size:191;primaryKey"`
	AccessRightsJSON string `gorm:"column:access_rights_json;type:text;not null"`
}

func (ResourceAccessRightsRecord) TableName() string { return "pm_resource_access_rights" }

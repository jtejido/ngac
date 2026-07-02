package store

import (
	"github.com/jtejido/ngac/pkg/core/common/artifact"
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

const (
	NodeLabel                   = "Node"
	PCLabel                     = "PC"
	OALabel                     = "OA"
	UALabel                     = "UA"
	OLabel                      = "O"
	ULabel                      = "U"
	ObligationLabel             = "Obligation"
	ResourceARSLabel            = "ResourceAccessRights"
	OperationLabel              = "AdminOp"
	ProhibitionLabel            = "Prohibition"
	ProcessLabel                = "Process"
	ArsetProperty               = "arset"
	InclusionSetProperty        = "inclusion_set"
	ExclusionSetProperty        = "exclusion_set"
	NameProperty                = "name"
	NodeIDProperty              = "node_id"
	ProcessProperty             = "process"
	IDProperty                  = "id"
	DataProperty                = "data"
	IsConjunctiveProperty       = "is_conjunctive"
	AssignmentRelationshipType  = "ASSIGNED_TO"
	AssociationRelationshipType = "ASSOCIATED_WITH"
	ProhibitionSubjectRelType   = "prohibition_subject"
	ProhibitionContainerRelType = "prohibition_container"
)

type TypeNamed = artifact.TypeNamed
type TypeResolver = artifact.TypeResolver
type ConstructorResolver = artifact.ConstructorResolver

type ProhibitionRecord struct {
	Name          string
	NodeID        int64
	Process       string
	AccessRights  []string
	InclusionSet  []int64
	ExclusionSet  []int64
	IsConjunctive bool
}

func GetNodeType(labels []string) (node.NodeType, error) {
	for _, label := range labels {
		nodeType, err := node.ToNodeType(label)
		if err == nil {
			return nodeType, nil
		}
	}

	return 0, exception.NewUnknownTypeException("")
}

func GetProhibitionFromRecord(record ProhibitionRecord) prohibition.Prohibition {
	inclusion := make(map[int64]struct{}, len(record.InclusionSet))
	for _, value := range record.InclusionSet {
		inclusion[value] = struct{}{}
	}

	exclusion := make(map[int64]struct{}, len(record.ExclusionSet))
	for _, value := range record.ExclusionSet {
		exclusion[value] = struct{}{}
	}

	accessRights := accessright.New(record.AccessRights...)
	if record.Process == "" {
		return *prohibition.NewNodeProhibition(record.Name, record.NodeID, accessRights, inclusion, exclusion, record.IsConjunctive).Prohibition
	}

	return *prohibition.NewProcessProhibition(record.Name, record.NodeID, record.Process, accessRights, inclusion, exclusion, record.IsConjunctive).Prohibition
}

func TypeToLabel(nodeType node.NodeType) string {
	switch nodeType {
	case node.OA:
		return OALabel
	case node.UA:
		return UALabel
	case node.U:
		return ULabel
	case node.O:
		return OLabel
	case node.PC:
		return PCLabel
	default:
		return ""
	}
}

func Serialize(obj any) (string, error) {
	return artifact.Serialize(obj)
}

func Deserialize(encoded string, resolver TypeResolver) (any, error) {
	return artifact.Deserialize(encoded, resolver)
}

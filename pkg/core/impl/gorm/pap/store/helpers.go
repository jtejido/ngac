package store

import (
	"encoding/json"
	"sort"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

func marshalStringMap(properties map[string]string) (string, error) {
	if properties == nil {
		properties = map[string]string{}
	}
	data, err := json.Marshal(properties)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unmarshalStringMap(data string) (map[string]string, error) {
	if data == "" {
		return map[string]string{}, nil
	}
	var properties map[string]string
	if err := json.Unmarshal([]byte(data), &properties); err != nil {
		return nil, err
	}
	if properties == nil {
		return map[string]string{}, nil
	}
	return properties, nil
}

func marshalAccessRightSet(arset accessright.AccessRightSet) (string, error) {
	values := make([]string, 0, len(arset))
	for value := range arset {
		values = append(values, value)
	}
	sort.Strings(values)
	data, err := json.Marshal(values)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unmarshalAccessRightSet(data string) (accessright.AccessRightSet, error) {
	if data == "" {
		return accessright.New(), nil
	}
	var values []string
	if err := json.Unmarshal([]byte(data), &values); err != nil {
		return nil, err
	}
	return accessright.NewFromSlice(values), nil
}

func marshalIDSet(values map[int64]struct{}) (string, error) {
	if values == nil {
		values = map[int64]struct{}{}
	}
	sorted := make([]int64, 0, len(values))
	for value := range values {
		sorted = append(sorted, value)
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	data, err := json.Marshal(sorted)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func unmarshalIDSet(data string) (map[int64]struct{}, error) {
	if data == "" {
		return map[int64]struct{}{}, nil
	}
	var values []int64
	if err := json.Unmarshal([]byte(data), &values); err != nil {
		return nil, err
	}
	out := make(map[int64]struct{}, len(values))
	for _, value := range values {
		out[value] = struct{}{}
	}
	return out, nil
}

func buildNode(record *NodeRecord) (*node.Node, error) {
	properties, err := unmarshalStringMap(record.PropertiesJSON)
	if err != nil {
		return nil, err
	}
	nodeType, err := node.ToNodeType(record.Type)
	if err != nil {
		return nil, err
	}
	return node.NewNodeWithProperties(record.ID, record.Name, nodeType, properties), nil
}

func buildAssociation(record AssociationRecord) (papgraph.Association, error) {
	arset, err := unmarshalAccessRightSet(record.AccessRightsJSON)
	if err != nil {
		return papgraph.Association{}, err
	}
	return papgraph.NewAssociation(record.SourceID, record.TargetID, arset), nil
}

func buildProhibition(record *ProhibitionRecord) (*prohibition.Prohibition, error) {
	arset, err := unmarshalAccessRightSet(record.AccessRightsJSON)
	if err != nil {
		return nil, err
	}
	inclusions, err := unmarshalIDSet(record.InclusionJSON)
	if err != nil {
		return nil, err
	}
	exclusions, err := unmarshalIDSet(record.ExclusionJSON)
	if err != nil {
		return nil, err
	}
	switch record.SubjectKind {
	case subjectKindNode:
		return prohibition.NewNodeProhibition(record.Name, record.SubjectNodeID, arset, inclusions, exclusions, record.IsConjunctive).Prohibition, nil
	case subjectKindProcess:
		return prohibition.NewProcessProhibition(record.Name, record.SubjectNodeID, record.Process, arset, inclusions, exclusions, record.IsConjunctive).Prohibition, nil
	default:
		return prohibition.NewNodeProhibition(record.Name, record.SubjectNodeID, arset, inclusions, exclusions, record.IsConjunctive).Prohibition, nil
	}
}

func operationName(op any) (string, error) {
	if named, ok := op.(interface{ GetName() string }); ok {
		return named.GetName(), nil
	}
	return "", exception.NewPMException("operation has no name")
}

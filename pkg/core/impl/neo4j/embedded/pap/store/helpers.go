package store

import (
	"fmt"
	"sort"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	neo4j "github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

func wrapNeo4jError(err error) error {
	if err == nil {
		return nil
	}
	return exception.WrapPMException(err)
}

func toNodeProperties(id int64, name string, properties map[string]string) map[string]any {
	out := map[string]any{
		IDProperty:   id,
		NameProperty: name,
	}
	for key, value := range properties {
		out[key] = value
	}
	return out
}

func recordNode(record *neo4j.Record, key string) (*node.Node, error) {
	raw, ok := record.Get(key)
	if !ok {
		return nil, exception.WrapPMException(fmt.Errorf("record missing key %s", key))
	}
	value, ok := raw.(map[string]any)
	if !ok {
		return nil, exception.WrapPMException(fmt.Errorf("record[%s] type = %T, want map[string]any", key, raw))
	}
	id, err := int64Value(value[IDProperty])
	if err != nil {
		return nil, err
	}
	name, _ := value[NameProperty].(string)
	labelValues, err := stringSliceValue(value["labels"])
	if err != nil {
		return nil, err
	}
	nodeType, err := GetNodeType(labelValues)
	if err != nil {
		return nil, err
	}
	properties := map[string]string{}
	if rawProps, ok := value["properties"].(map[string]any); ok {
		for k, v := range rawProps {
			if k == IDProperty || k == NameProperty {
				continue
			}
			properties[k] = fmt.Sprint(v)
		}
	}
	return node.NewNodeWithProperties(id, name, nodeType, properties), nil
}

func int64Value(value any) (int64, error) {
	switch v := value.(type) {
	case int64:
		return v, nil
	case int:
		return int64(v), nil
	case float64:
		return int64(v), nil
	default:
		return 0, exception.WrapPMException(fmt.Errorf("value %v has unsupported numeric type %T", value, value))
	}
}

func stringSliceValue(value any) ([]string, error) {
	switch v := value.(type) {
	case []string:
		return append([]string{}, v...), nil
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			out = append(out, fmt.Sprint(item))
		}
		return out, nil
	default:
		return nil, exception.WrapPMException(fmt.Errorf("value %v has unsupported slice type %T", value, value))
	}
}

func accessRightSetValue(value any) (accessright.AccessRightSet, error) {
	values, err := stringSliceValue(value)
	if err != nil {
		return nil, err
	}
	return accessright.New(values...), nil
}

func idsToInt64Slice(values map[int64]struct{}) []int64 {
	out := make([]int64, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func int64SliceToSet(values []int64) map[int64]struct{} {
	out := make(map[int64]struct{}, len(values))
	for _, value := range values {
		out[value] = struct{}{}
	}
	return out
}

func containsAllProperties(all map[string]string, required map[string]string) bool {
	for key, value := range required {
		if value == node.Wildcard {
			if _, ok := all[key]; !ok {
				return false
			}
			continue
		}
		if all[key] != value {
			return false
		}
	}
	return true
}

func buildAssociation(source, target int64, rawARSet any) (papgraph.Association, error) {
	arset, err := accessRightSetValue(rawARSet)
	if err != nil {
		return papgraph.Association{}, err
	}
	return papgraph.NewAssociation(source, target, arset), nil
}

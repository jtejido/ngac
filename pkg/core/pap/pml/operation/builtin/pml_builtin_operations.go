package builtin

import (
	"fmt"
	"sort"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

var (
	nodeNameParam = param.NewFormalParameter("node_name", typepkg.STRING_TYPE)

	builtinOperations = map[string]operation.Op{
		"contains":                     NewContains(),
		"contains_key":                 NewContainsKey(),
		"append":                       NewAppend(),
		"append_all":                   NewAppendAll(),
		"env":                          NewEnv(),
		"get_associations_with_source": NewGetAssociationsWithSource(),
		"get_associations_with_target": NewGetAssociationsWithTarget(),
		"get_adjacent_ascendants":      NewGetAdjacentAscendants(),
		"get_adjacent_descendants":     NewGetAdjacentDescendants(),
		"get_node_properties":          NewGetNodeProperties(),
		"get_node_type":                NewGetNodeType(),
		"has_property_key":             NewHasPropertyKey(),
		"has_property_value":           NewHasPropertyValue(),
		"node_exists":                  NewNodeExists(),
		"get_node":                     NewGetNode(),
		"search":                       NewSearch(),
		"name":                         NewName(),
		"id":                           NewID(),
		"get_policy_class_ids":         NewGetPolicyClassIds(),
		"self_compute_privileges":      NewSelfAccessComputePrivileges(),
		"self_compute_adjacent_ascendant_privileges":  NewSelfAccessComputeAdjacentAscendantPrivileges(),
		"self_compute_privileges_batch":               NewSelfAccessComputePrivilegesBatch(),
		"self_compute_denied_privileges":              NewSelfAccessComputeDeniedPrivileges(),
		"self_compute_subgraph_privileges":            NewSelfAccessComputeSubgraphPrivileges(),
		"self_compute_adjacent_descendant_privileges": NewSelfAccessComputeAdjacentDescendantPrivileges(),
		"self_compute_personal_object_system":         NewSelfAccessComputePersonalObjectSystem(),
		"is_null":                                     NewIsNull(),
	}
)

func BuiltinOperations() map[string]operation.Op {
	out := make(map[string]operation.Op, len(builtinOperations))
	for name, op := range builtinOperations {
		out[name] = op
	}
	return out
}

func IsBuiltinOperation(operationName string) bool {
	_, ok := builtinOperations[operationName]
	return ok
}

func sortedAccessRightList(arset accessright.AccessRightSet) []string {
	out := make([]string, 0, len(arset))
	for accessRight := range arset {
		out = append(out, accessRight)
	}
	sort.Strings(out)
	return out
}

func nodeValueMap(n *commonnode.Node) map[string]any {
	return map[string]any{
		"name":       n.GetName(),
		"type":       n.GetType().String(),
		"properties": n.GetProperties(),
	}
}

func associationValueMap(graphQuery query.GraphQuery, association papgraph.Association) (map[string]any, error) {
	source, err := graphQuery.GetNodeByID(association.Source())
	if err != nil {
		return nil, err
	}
	target, err := graphQuery.GetNodeByID(association.Target())
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"ua":     source.GetName(),
		"target": target.GetName(),
		"arset":  sortedAccessRightList(association.AccessRightSet()),
	}, nil
}

func nameListForNodeIDs(graphQuery query.GraphQuery, nodeIDs []int64) ([]string, error) {
	out := make([]string, 0, len(nodeIDs))
	for _, nodeID := range nodeIDs {
		n, err := graphQuery.GetNodeByID(nodeID)
		if err != nil {
			return nil, err
		}
		out = append(out, n.GetName())
	}
	return out, nil
}

func nodePrivilegeValueMap(values map[*commonnode.Node]accessright.AccessRightSet) map[string][]string {
	out := make(map[string][]string, len(values))
	for n, arset := range values {
		out[n.GetName()] = sortedAccessRightList(arset)
	}
	return out
}

func flattenSubgraphPrivilegeValues(current subgraph.SubgraphPrivileges, out map[string][]string) {
	out[current.Node().GetName()] = sortedAccessRightList(current.Privileges())
	for _, child := range current.Ascendants() {
		flattenSubgraphPrivilegeValues(child, out)
	}
}

func stringSliceFromListValue(value any) []string {
	list := value.([]any)
	out := make([]string, 0, len(list))
	for _, item := range list {
		out = append(out, fmt.Sprint(item))
	}
	return out
}

func stringMapFromMapValue(value any) map[string]string {
	m := value.(map[any]any)
	out := make(map[string]string, len(m))
	for key, item := range m {
		out[fmt.Sprint(key)] = fmt.Sprint(item)
	}
	return out
}

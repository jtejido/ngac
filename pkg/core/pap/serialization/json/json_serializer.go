package json

import (
	"encoding/json"
	"sort"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	papevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	papresponse "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query"
)

type JSONSerializer struct{}

func (s JSONSerializer) Serialize(policyQuery query.PolicyQuery) (string, error) {
	policy, err := s.BuildJSONPolicy(policyQuery)
	if err != nil {
		return "", err
	}

	data, err := json.MarshalIndent(policy, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func (s JSONSerializer) BuildJSONPolicy(policyQuery query.PolicyQuery) (*JSONPolicy, error) {
	resourceAccessRights, err := policyQuery.Operations().GetResourceAccessRights()
	if err != nil {
		return nil, err
	}

	graphJSON, err := s.buildGraphJSON(policyQuery)
	if err != nil {
		return nil, err
	}

	prohibitionsJSON, err := s.buildProhibitionsJSON(policyQuery)
	if err != nil {
		return nil, err
	}

	obligationsJSON, err := s.buildObligationsJSON(policyQuery)
	if err != nil {
		return nil, err
	}

	policy := &JSONPolicy{
		Graph:        graphJSON,
		Prohibitions: prohibitionsJSON,
		Obligations:  obligationsJSON,
	}
	if sorted := sortedAccessRights(resourceAccessRights); len(sorted) > 0 {
		policy.ResourceAccessRights = sorted
	}
	return policy, nil
}

func (s JSONSerializer) buildGraphJSON(policyQuery query.PolicyQuery) (*JSONGraph, error) {
	pcs, err := s.buildNodesOfType(policyQuery, commonnode.PC)
	if err != nil {
		return nil, err
	}
	uas, err := s.buildUserAttributes(policyQuery)
	if err != nil {
		return nil, err
	}
	oas, err := s.buildNodesOfType(policyQuery, commonnode.OA)
	if err != nil {
		return nil, err
	}
	users, err := s.buildNodesOfType(policyQuery, commonnode.U)
	if err != nil {
		return nil, err
	}
	objects, err := s.buildNodesOfType(policyQuery, commonnode.O)
	if err != nil {
		return nil, err
	}

	return &JSONGraph{
		PCs:     pcs,
		UAs:     uas,
		OAs:     oas,
		Users:   users,
		Objects: objects,
	}, nil
}

func (s JSONSerializer) buildNodesOfType(policyQuery query.PolicyQuery, typ commonnode.NodeType) ([]JSONNode, error) {
	nodes, err := policyQuery.Graph().Search(typ, map[string]string{})
	if err != nil {
		return nil, err
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].GetID() < nodes[j].GetID() })

	out := make([]JSONNode, 0, len(nodes))
	for _, n := range nodes {
		if typ == commonnode.PC && admin.IsAdminPolicyNode(n.GetID()) {
			continue
		}
		if typ != commonnode.PC && s.isUnmodifiedAdminNodeOrTarget(policyQuery, n.GetID()) {
			continue
		}
		assignments, err := policyQuery.Graph().GetAdjacentDescendants(n.GetID())
		if err != nil {
			return nil, err
		}
		if typ == commonnode.PC {
			assignments = nil
		}
		out = append(out, JSONNode{
			ID:          n.GetID(),
			Name:        n.GetName(),
			Properties:  propertiesToJSON(n.GetProperties()),
			Assignments: sortedIDs(assignments),
		})
	}

	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func (s JSONSerializer) buildUserAttributes(policyQuery query.PolicyQuery) ([]JSONNode, error) {
	nodes, err := policyQuery.Graph().Search(commonnode.UA, map[string]string{})
	if err != nil {
		return nil, err
	}
	sort.Slice(nodes, func(i, j int) bool { return nodes[i].GetID() < nodes[j].GetID() })

	out := make([]JSONNode, 0, len(nodes))
	for _, n := range nodes {
		assignments, err := policyQuery.Graph().GetAdjacentDescendants(n.GetID())
		if err != nil {
			return nil, err
		}
		assocs, err := policyQuery.Graph().GetAssociationsWithSource(n.GetID())
		if err != nil {
			return nil, err
		}
		out = append(out, JSONNode{
			ID:           n.GetID(),
			Name:         n.GetName(),
			Properties:   propertiesToJSON(n.GetProperties()),
			Assignments:  sortedIDs(assignments),
			Associations: associationsToJSON(assocs),
		})
	}

	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

func (s JSONSerializer) buildProhibitionsJSON(policyQuery query.PolicyQuery) ([]JSONProhibition, error) {
	prohibitions, err := policyQuery.Prohibitions().GetProhibitions()
	if err != nil {
		return nil, err
	}
	if len(prohibitions) == 0 {
		return nil, nil
	}

	sort.Slice(prohibitions, func(i, j int) bool { return prohibitions[i].Name < prohibitions[j].Name })
	out := make([]JSONProhibition, 0, len(prohibitions))
	for _, p := range prohibitions {
		jsonProhibition := JSONProhibition{
			Name:           p.Name,
			AccessRightSet: sortedAccessRights(p.AccessRights()),
			InclusionSet:   sortedSetIDs(p.Inclusions()),
			ExclusionSet:   sortedSetIDs(p.Exclusions()),
			Conjunctive:    p.Conjunctive(),
			Process:        p.Process,
		}
		if id, ok := p.SubjectNodeID(); ok {
			idCopy := id
			jsonProhibition.NodeID = &idCopy
		}
		if id, ok := p.SubjectUserID(); ok {
			idCopy := id
			jsonProhibition.UserID = &idCopy
		}
		out = append(out, jsonProhibition)
	}
	return out, nil
}

func (s JSONSerializer) buildObligationsJSON(policyQuery query.PolicyQuery) ([]JSONObligation, error) {
	obligations, err := policyQuery.Obligations().GetObligations()
	if err != nil {
		return nil, err
	}
	if len(obligations) == 0 {
		return nil, nil
	}

	sort.Slice(obligations, func(i, j int) bool { return obligations[i].Name() < obligations[j].Name() })
	out := make([]JSONObligation, 0, len(obligations))
	for _, ob := range obligations {
		authorID, err := resolveAuthorID(policyQuery.Graph(), ob)
		if err != nil {
			return nil, err
		}
		out = append(out, obligationToJSON(authorID, ob))
	}
	return out, nil
}

func (s JSONSerializer) isUnmodifiedAdminNodeOrTarget(policyQuery query.PolicyQuery, nodeID int64) bool {
	if !admin.IsAdminPolicyNode(nodeID) {
		return false
	}
	descendants, err := policyQuery.Graph().GetAdjacentDescendants(nodeID)
	if err != nil {
		return false
	}
	return len(descendants) == 1
}

func resolveAuthorID(graphQuery query.GraphQuery, ob obligation.Obligation) (int64, error) {
	ids, err := ob.Author().ResolveNodeIDs(graphQuery)
	if err != nil {
		return 0, err
	}
	return ids[0], nil
}

func obligationToJSON(authorID int64, ob obligation.Obligation) JSONObligation {
	eventPattern := ob.EventPattern()
	resp := ob.Response()
	return JSONObligation{
		Name:   ob.Name(),
		Author: authorID,
		EventPattern: JSONEventPattern{
			SubjectPattern:   cloneAnyJSONValue(eventPattern.SubjectPattern),
			OperationPattern: cloneAnyJSONValue(eventPattern.OperationPattern),
		},
		Response: JSONObligationReply{
			EventContextVariable: resp.EventContextVariable,
			Statements:           cloneAnySlice(resp.Statements),
		},
	}
}

func propertiesToJSON(properties map[string]string) []JSONProperty {
	if len(properties) == 0 {
		return nil
	}
	keys := make([]string, 0, len(properties))
	for key := range properties {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]JSONProperty, 0, len(keys))
	for _, key := range keys {
		out = append(out, JSONProperty{Key: key, Value: properties[key]})
	}
	return out
}

func associationsToJSON(assocs []graph.Association) []JSONAssociation {
	if len(assocs) == 0 {
		return nil
	}
	sort.Slice(assocs, func(i, j int) bool {
		if assocs[i].Target() == assocs[j].Target() {
			return len(assocs[i].AccessRightSet()) < len(assocs[j].AccessRightSet())
		}
		return assocs[i].Target() < assocs[j].Target()
	})
	out := make([]JSONAssociation, 0, len(assocs))
	for _, assoc := range assocs {
		out = append(out, JSONAssociation{
			Target: assoc.Target(),
			ARSet:  sortedAccessRights(assoc.AccessRightSet()),
		})
	}
	return out
}

func sortedAccessRights(set accessright.AccessRightSet) []string {
	if len(set) == 0 {
		return nil
	}
	out := make([]string, 0, len(set))
	for accessRight := range set {
		out = append(out, accessRight)
	}
	sort.Strings(out)
	return out
}

func sortedSetIDs(ids map[int64]struct{}) []int64 {
	if len(ids) == 0 {
		return nil
	}
	out := make([]int64, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func sortedIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return nil
	}
	out := append([]int64{}, ids...)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func cloneAnySlice(values []any) []any {
	if len(values) == 0 {
		return nil
	}
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = cloneAnyJSONValue(value)
	}
	return out
}

func cloneAnyJSONValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, val := range v {
			out[key] = cloneAnyJSONValue(val)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, val := range v {
			out[i] = cloneAnyJSONValue(val)
		}
		return out
	case papevent.EventPattern:
		return JSONEventPattern{
			SubjectPattern:   cloneAnyJSONValue(v.SubjectPattern),
			OperationPattern: cloneAnyJSONValue(v.OperationPattern),
		}
	case papresponse.ObligationResponse:
		return JSONObligationReply{
			EventContextVariable: v.EventContextVariable,
			Statements:           cloneAnySlice(v.Statements),
		}
	default:
		return v
	}
}

var (
	_ = prohibition.Prohibition{}
)

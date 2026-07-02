package json

import (
	"encoding/json"
	"math"
	"slices"
	"sort"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/serialization"
)

type JSONDeserializer struct{}

func (d JSONDeserializer) Deserialize(pap serialization.PolicyMachine, input string) error {
	var policy JSONPolicy
	if err := json.Unmarshal([]byte(input), &policy); err != nil {
		return err
	}

	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.NewFromSlice(policy.ResourceAccessRights)); err != nil {
		return err
	}

	graph := policy.Graph
	if graph == nil {
		graph = &JSONGraph{}
	}

	if err := d.createGraph(pap, graph); err != nil {
		return err
	}
	if err := d.createProhibitions(pap, policy.Prohibitions); err != nil {
		return err
	}
	if err := d.createObligations(pap, policy.Obligations); err != nil {
		return err
	}
	return nil
}

func (d JSONDeserializer) createGraph(pap serialization.PolicyMachine, graph *JSONGraph) error {
	if err := d.createNodes(pap, commonnode.PC, graph.PCs); err != nil {
		return err
	}
	if err := d.createNodes(pap, commonnode.UA, graph.UAs); err != nil {
		return err
	}
	if err := d.createNodes(pap, commonnode.OA, graph.OAs); err != nil {
		return err
	}
	if err := d.createNodes(pap, commonnode.U, graph.Users); err != nil {
		return err
	}
	if err := d.createNodes(pap, commonnode.O, graph.Objects); err != nil {
		return err
	}

	for _, nodes := range [][]JSONNode{graph.UAs, graph.OAs, graph.Users, graph.Objects} {
		if err := d.createAssignments(pap, nodes); err != nil {
			return err
		}
	}
	return d.createAssociations(pap, graph.UAs)
}

func (d JSONDeserializer) createNodes(pap serialization.PolicyMachine, typ commonnode.NodeType, nodes []JSONNode) error {
	for _, node := range nodes {
		exists, err := pap.PolicyStore().Graph().NodeExistsByID(node.ID)
		if err != nil {
			return err
		}
		if !exists {
			if err := pap.PolicyStore().Graph().CreateNode(node.ID, node.Name, typ); err != nil {
				return err
			}
		}
		if err := pap.PolicyStore().Graph().SetNodeProperties(node.ID, jsonPropertiesToMap(node.Properties)); err != nil {
			return err
		}
	}
	return nil
}

func (d JSONDeserializer) createAssignments(pap serialization.PolicyMachine, nodes []JSONNode) error {
	for _, node := range nodes {
		assignments := append([]int64{}, node.Assignments...)
		sort.Slice(assignments, func(i, j int) bool { return assignments[i] < assignments[j] })
		for _, assignment := range assignments {
			ascendants, err := pap.PolicyStore().Graph().GetAdjacentAscendants(node.ID)
			if err != nil {
				return err
			}
			if slices.Contains(ascendants, assignment) {
				continue
			}
			if err := pap.PolicyStore().Graph().CreateAssignment(node.ID, assignment); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d JSONDeserializer) createAssociations(pap serialization.PolicyMachine, uas []JSONNode) error {
	for _, ua := range uas {
		for _, assoc := range ua.Associations {
			if err := pap.PolicyStore().Graph().CreateAssociation(ua.ID, assoc.Target, accessright.NewFromSlice(assoc.ARSet)); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d JSONDeserializer) createProhibitions(pap serialization.PolicyMachine, prohibitions []JSONProhibition) error {
	for _, p := range prohibitions {
		arset := accessright.NewFromSlice(p.AccessRightSet)
		inclusions := idsToSet(p.InclusionSet)
		exclusions := idsToSet(p.ExclusionSet)
		switch {
		case p.NodeID != nil:
			if err := pap.Modify().Prohibitions().CreateNodeProhibition(p.Name, *p.NodeID, arset, inclusions, exclusions, p.Conjunctive); err != nil {
				return err
			}
		case p.UserID != nil:
			if err := pap.Modify().Prohibitions().CreateProcessProhibition(p.Name, *p.UserID, p.Process, arset, inclusions, exclusions, p.Conjunctive); err != nil {
				return err
			}
		}
	}
	return nil
}

func (d JSONDeserializer) createObligations(pap serialization.PolicyMachine, obligations []JSONObligation) error {
	for _, ob := range obligations {
		eventPattern := event.NewEventPattern(
			normalizeJSONValue(ob.EventPattern.SubjectPattern),
			normalizeJSONValue(ob.EventPattern.OperationPattern),
		)
		resp := response.NewObligationResponse(
			ob.Response.EventContextVariable,
			normalizeAnySlice(ob.Response.Statements),
		)
		if err := pap.Modify().Obligations().CreateObligation(
			policyctx.UserNodeByID(ob.Author),
			ob.Name,
			eventPattern,
			resp,
		); err != nil {
			return err
		}
	}
	return nil
}

func jsonPropertiesToMap(properties []JSONProperty) map[string]string {
	out := make(map[string]string, len(properties))
	for _, property := range properties {
		out[property.Key] = property.Value
	}
	return out
}

func idsToSet(ids []int64) map[int64]struct{} {
	out := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		out[id] = struct{}{}
	}
	return out
}

func normalizeAnySlice(values []any) []any {
	if len(values) == 0 {
		return nil
	}
	out := make([]any, len(values))
	for i, value := range values {
		out[i] = normalizeJSONValue(value)
	}
	return out
}

func normalizeJSONValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		if len(v) == 0 {
			return struct{}{}
		}
		out := make(map[string]any, len(v))
		for key, inner := range v {
			out[key] = normalizeJSONValue(inner)
		}
		return out
	case []any:
		out := make([]any, len(v))
		for i, inner := range v {
			out[i] = normalizeJSONValue(inner)
		}
		return out
	case float64:
		if math.Trunc(v) == v {
			return int64(v)
		}
		return v
	default:
		return v
	}
}

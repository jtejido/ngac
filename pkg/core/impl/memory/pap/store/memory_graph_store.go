package store

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

type MemoryGraphStore struct {
	MemoryStore
}

func NewMemoryGraphStore(policy *MemoryPolicy, tx *MemoryTx, txCmdTracker *TxCmdTracker) *MemoryGraphStore {
	return &MemoryGraphStore{MemoryStore: NewMemoryStore(policy, tx, txCmdTracker)}
}

func (s *MemoryGraphStore) CreateNode(id int64, name string, typ node.NodeType) error {
	switch typ {
	case node.PC:
		s.policy.AddNode(NewVertexPolicyClass(id, name))
	case node.OA, node.UA:
		s.policy.AddNode(NewVertexAttribute(id, name, typ))
	case node.O, node.U:
		s.policy.AddNode(NewVertexLeaf(id, name, typ))
	}
	s.txCmdTracker.TrackOp(*s.tx, CreateNodeTxCmd{id: id})
	return nil
}

func (s *MemoryGraphStore) DeleteNode(id int64) error {
	vertex := s.policy.graph[id]
	if vertex == nil {
		return nil
	}
	descs := append([]int64{}, vertex.AdjacentDescendants()...)
	incoming := append([]papgraph.Association{}, vertex.IncomingAssociations()...)
	outgoing := append([]papgraph.Association{}, vertex.OutgoingAssociations()...)

	for _, desc := range descs {
		if err := s.DeleteAssignment(id, desc); err != nil {
			return err
		}
	}
	for _, association := range incoming {
		if s.policy.graph[association.Source()] == nil {
			continue
		}
		if err := s.DeleteAssociation(association.Source(), association.Target()); err != nil {
			return err
		}
	}
	for _, association := range outgoing {
		if s.policy.graph[association.Target()] == nil {
			continue
		}
		if err := s.DeleteAssociation(association.Source(), association.Target()); err != nil {
			return err
		}
	}

	delete(s.policy.graph, id)
	delete(s.policy.nameToIDs, vertex.Name())
	if vertex.Type() == node.PC {
		delete(s.policy.pcs, id)
	}

	s.txCmdTracker.TrackOp(*s.tx, DeleteNodeTxCmd{
		id:           id,
		nodeToDelete: node.NewNodeWithProperties(id, vertex.Name(), vertex.Type(), vertex.Properties()),
		descendants:  vertex.AdjacentDescendants(),
	})
	return nil
}

func (s *MemoryGraphStore) SetNodeProperties(id int64, newProperties map[string]string) error {
	vertex := s.policy.graph[id]
	oldProperties := vertex.Properties()
	if len(oldProperties) == 0 && len(newProperties) == 0 {
		return nil
	}
	if vertexWithProps, ok := vertex.(VertexWithProps); ok {
		if len(newProperties) == 0 {
			s.policy.graph[id] = vertexWithProps.vertex
		} else {
			s.policy.graph[id] = NewVertexWithProps(id, vertexWithProps.vertex, newProperties)
		}
	} else {
		s.policy.graph[id] = NewVertexWithProps(id, vertex, newProperties)
	}
	s.txCmdTracker.TrackOp(*s.tx, SetNodePropertiesTxCmd{id: id, oldProperties: oldProperties})
	return nil
}

func (s *MemoryGraphStore) CreateAssignment(start, end int64) error {
	s.policy.graph[start].AddAssignment(start, end)
	s.policy.graph[end].AddAssignment(start, end)
	s.txCmdTracker.TrackOp(*s.tx, CreateAssignmentTxCmd{ascendant: start, descendant: end})
	return nil
}

func (s *MemoryGraphStore) DeleteAssignment(start, end int64) error {
	s.policy.graph[start].DeleteAssignment(start, end)
	s.policy.graph[end].DeleteAssignment(start, end)
	s.txCmdTracker.TrackOp(*s.tx, DeleteAssignmentTxCmd{ascendant: start, descendant: end})
	return nil
}

func (s *MemoryGraphStore) CreateAssociation(ua, target int64, arset accessright.AccessRightSet) error {
	_ = s.DeleteAssociation(ua, target)
	s.policy.graph[ua].AddAssociation(ua, target, arset)
	s.policy.graph[target].AddAssociation(ua, target, arset)
	s.txCmdTracker.TrackOp(*s.tx, CreateAssociationTxCmd{source: ua, target: target})
	return nil
}

func (s *MemoryGraphStore) DeleteAssociation(ua, target int64) error {
	vertex := s.policy.graph[ua]
	arset := accessright.New()
	if vertex != nil {
		for _, association := range vertex.OutgoingAssociations() {
			if association.Target() == target {
				arset = association.AccessRightSet().Clone()
			}
		}
	}
	if s.policy.graph[ua] != nil {
		s.policy.graph[ua].DeleteAssociation(ua, target)
	}
	if s.policy.graph[target] != nil {
		s.policy.graph[target].DeleteAssociation(ua, target)
	}
	s.txCmdTracker.TrackOp(*s.tx, DeleteAssociationTxCmd{ua: ua, target: target, accessRightSet: arset})
	return nil
}

func (s *MemoryGraphStore) GetNodeByID(id int64) (*node.Node, error) {
	vertex := s.policy.graph[id]
	if vertex == nil {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	return node.NewNodeWithProperties(vertex.ID(), vertex.Name(), vertex.Type(), vertex.Properties()), nil
}

func (s *MemoryGraphStore) GetNodeByName(name string) (*node.Node, error) {
	id, ok := s.policy.nameToIDs[name]
	if !ok {
		return nil, exception.NewNodeDoesNotExistException(name)
	}
	vertex := s.policy.graph[id]
	return node.NewNodeWithProperties(vertex.ID(), vertex.Name(), vertex.Type(), vertex.Properties()), nil
}

func (s *MemoryGraphStore) NodeExistsByID(id int64) (bool, error) {
	_, ok := s.policy.graph[id]
	return ok, nil
}

func (s *MemoryGraphStore) NodeExistsByName(name string) (bool, error) {
	_, ok := s.policy.nameToIDs[name]
	return ok, nil
}

func (s *MemoryGraphStore) Search(typ node.NodeType, properties map[string]string) ([]int64, error) {
	nodes := s.filterByType(typ)
	return s.filterByProperties(nodes, properties)
}

func (s *MemoryGraphStore) GetPolicyClasses() ([]int64, error) {
	out := make([]int64, 0, len(s.policy.pcs))
	for id := range s.policy.pcs {
		out = append(out, id)
	}
	return out, nil
}

func (s *MemoryGraphStore) GetAdjacentDescendants(id int64) ([]int64, error) {
	vertex := s.policy.graph[id]
	if vertex == nil {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	return vertex.AdjacentDescendants(), nil
}

func (s *MemoryGraphStore) GetAdjacentAscendants(id int64) ([]int64, error) {
	vertex := s.policy.graph[id]
	if vertex == nil {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	return vertex.AdjacentAscendants(), nil
}

func (s *MemoryGraphStore) GetAssociationsWithSource(uaID int64) ([]papgraph.Association, error) {
	vertex := s.policy.graph[uaID]
	if vertex == nil {
		return nil, exception.NewNodeDoesNotExistExceptionByID(uaID)
	}
	return vertex.OutgoingAssociations(), nil
}

func (s *MemoryGraphStore) GetAssociationsWithTarget(targetID int64) ([]papgraph.Association, error) {
	vertex := s.policy.graph[targetID]
	if vertex == nil {
		return nil, exception.NewNodeDoesNotExistExceptionByID(targetID)
	}
	return vertex.IncomingAssociations(), nil
}

func (s *MemoryGraphStore) GetPolicyClassDescendants(id int64) ([]int64, error) {
	pcs := map[int64]struct{}{}
	walker := papdag.NewDepthFirstGraphWalker(s.GetAdjacentDescendants)
	walker.WithVisitor(func(n int64) error {
		visited, err := s.GetNodeByID(n)
		if err != nil {
			return err
		}
		if visited.GetType() == node.PC {
			pcs[n] = struct{}{}
		}
		return nil
	})
	if err := walker.Walk(id); err != nil {
		return nil, err
	}
	delete(pcs, id)
	return mapKeysInt64(pcs), nil
}

func (s *MemoryGraphStore) GetAttributeDescendants(id int64) ([]int64, error) {
	attrs := map[int64]struct{}{}
	walker := papdag.NewDepthFirstGraphWalker(s.GetAdjacentDescendants)
	walker.WithVisitor(func(n int64) error {
		visited, err := s.GetNodeByID(n)
		if err != nil {
			return err
		}
		if visited.GetType() == node.UA || visited.GetType() == node.OA {
			attrs[n] = struct{}{}
		}
		return nil
	})
	if err := walker.Walk(id); err != nil {
		return nil, err
	}
	delete(attrs, id)
	return mapKeysInt64(attrs), nil
}

func (s *MemoryGraphStore) GetDescendantSubgraph(id int64) (subgraph.Subgraph, error) {
	adjacent, err := s.GetAdjacentDescendants(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	adjacentSubgraphs := make([]subgraph.Subgraph, 0, len(adjacent))
	for _, next := range adjacent {
		sg, err := s.GetDescendantSubgraph(next)
		if err != nil {
			return subgraph.Subgraph{}, err
		}
		adjacentSubgraphs = append(adjacentSubgraphs, sg)
	}
	n, err := s.GetNodeByID(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	return subgraph.NewSubgraph(n, adjacentSubgraphs), nil
}

func (s *MemoryGraphStore) GetAscendantSubgraph(id int64) (subgraph.Subgraph, error) {
	adjacent, err := s.GetAdjacentAscendants(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	adjacentSubgraphs := make([]subgraph.Subgraph, 0, len(adjacent))
	for _, next := range adjacent {
		sg, err := s.GetAscendantSubgraph(next)
		if err != nil {
			return subgraph.Subgraph{}, err
		}
		adjacentSubgraphs = append(adjacentSubgraphs, sg)
	}
	n, err := s.GetNodeByID(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	return subgraph.NewSubgraph(n, adjacentSubgraphs), nil
}

func (s *MemoryGraphStore) IsAscendant(asc, dsc int64) (bool, error) {
	found := false
	walker := papdag.NewDepthFirstGraphWalker(s.GetAdjacentAscendants)
	walker.WithVisitor(func(n int64) error {
		if n == asc {
			found = true
		}
		return nil
	})
	walker.WithAllPathShortCircuit(func(n int64) (bool, error) { return n == asc, nil })
	if err := walker.Walk(dsc); err != nil {
		return false, err
	}
	return found, nil
}

func (s *MemoryGraphStore) IsDescendant(asc, dsc int64) (bool, error) {
	found := false
	walker := papdag.NewDepthFirstGraphWalker(s.GetAdjacentDescendants)
	walker.WithVisitor(func(n int64) error {
		if n == dsc {
			found = true
		}
		return nil
	})
	walker.WithAllPathShortCircuit(func(n int64) (bool, error) { return n == dsc, nil })
	if err := walker.Walk(asc); err != nil {
		return false, err
	}
	return found, nil
}

func (s *MemoryGraphStore) filterByProperties(nodes []int64, properties map[string]string) ([]int64, error) {
	results := make([]int64, 0)
	if len(properties) == 0 {
		return append(results, nodes...), nil
	}
	for _, n := range nodes {
		nodeProperties, err := s.GetNodeByID(n)
		if err != nil {
			return nil, err
		}
		if !hasAllKeys(nodeProperties.GetProperties(), properties) || !valuesMatch(nodeProperties.GetProperties(), properties) {
			continue
		}
		results = append(results, n)
	}
	return results, nil
}

func (s *MemoryGraphStore) filterByType(typ node.NodeType) []int64 {
	nodes := make([]int64, 0)
	if typ == node.ANY {
		for id := range s.policy.graph {
			nodes = append(nodes, id)
		}
		return nodes
	}
	if typ == node.PC {
		for id := range s.policy.pcs {
			nodes = append(nodes, id)
		}
		return nodes
	}
	for id, vertex := range s.policy.graph {
		if vertex.Type() == typ {
			nodes = append(nodes, id)
		}
	}
	return nodes
}

func valuesMatch(nodeProperties, checkProperties map[string]string) bool {
	for checkKey, checkValue := range checkProperties {
		if checkValue != nodeProperties[checkKey] && checkValue != node.Wildcard {
			return false
		}
	}
	return true
}

func hasAllKeys(nodeProperties, checkProperties map[string]string) bool {
	for key := range checkProperties {
		if _, ok := nodeProperties[key]; !ok {
			return false
		}
	}
	return true
}

func mapKeysInt64(m map[int64]struct{}) []int64 {
	out := make([]int64, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

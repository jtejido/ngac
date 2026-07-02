package store

import (
	"slices"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

type GormGraphStore struct {
	baseGormStore
}

func (s *GormGraphStore) CreateNode(id int64, name string, typ node.NodeType) error {
	propertiesJSON, err := marshalStringMap(nil)
	if err != nil {
		return err
	}
	return s.policyStore.repositories.Nodes().Create(s.db(), NodeRecord{
		ID:             id,
		Name:           name,
		Type:           typ.String(),
		PropertiesJSON: propertiesJSON,
	})
}

func (s *GormGraphStore) DeleteNode(id int64) error {
	db := s.db()
	if err := db.Delete(&AssociationRecord{}, "source_id = ? OR target_id = ?", id, id).Error; err != nil {
		return err
	}
	if err := db.Delete(&AssignmentRecord{}, "start_id = ? OR end_id = ?", id, id).Error; err != nil {
		return err
	}
	return s.policyStore.repositories.Nodes().Delete(db, id)
}

func (s *GormGraphStore) SetNodeProperties(id int64, properties map[string]string) error {
	propertiesJSON, err := marshalStringMap(properties)
	if err != nil {
		return err
	}
	return s.policyStore.repositories.Nodes().UpdateProperties(s.db(), id, propertiesJSON)
}

func (s *GormGraphStore) CreateAssignment(start, end int64) error {
	return s.policyStore.repositories.Assignments().Create(s.db(), AssignmentRecord{StartID: start, EndID: end})
}

func (s *GormGraphStore) DeleteAssignment(start, end int64) error {
	return s.policyStore.repositories.Assignments().Delete(s.db(), start, end)
}

func (s *GormGraphStore) CreateAssociation(ua, target int64, arset accessright.AccessRightSet) error {
	encoded, err := marshalAccessRightSet(arset)
	if err != nil {
		return err
	}
	return s.policyStore.repositories.Associations().Upsert(s.db(), AssociationRecord{
		SourceID:         ua,
		TargetID:         target,
		AccessRightsJSON: encoded,
	})
}

func (s *GormGraphStore) DeleteAssociation(ua, target int64) error {
	return s.policyStore.repositories.Associations().Delete(s.db(), ua, target)
}

func (s *GormGraphStore) GetNodeByID(id int64) (*node.Node, error) {
	record, err := s.policyStore.repositories.Nodes().FindByID(s.db(), id)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	return buildNode(record)
}

func (s *GormGraphStore) GetNodeByName(name string) (*node.Node, error) {
	record, err := s.policyStore.repositories.Nodes().FindByName(s.db(), name)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, exception.NewNodeDoesNotExistException(name)
	}
	return buildNode(record)
}

func (s *GormGraphStore) NodeExistsByID(id int64) (bool, error) {
	record, err := s.policyStore.repositories.Nodes().FindByID(s.db(), id)
	return record != nil, err
}

func (s *GormGraphStore) NodeExistsByName(name string) (bool, error) {
	record, err := s.policyStore.repositories.Nodes().FindByName(s.db(), name)
	return record != nil, err
}

func (s *GormGraphStore) Search(typ node.NodeType, properties map[string]string) ([]int64, error) {
	var records []NodeRecord
	var err error
	if typ == node.ANY {
		records, err = s.policyStore.repositories.Nodes().List(s.db())
	} else {
		records, err = s.policyStore.repositories.Nodes().ListByType(s.db(), typ.String())
	}
	if err != nil {
		return nil, err
	}

	out := make([]int64, 0, len(records))
	for _, record := range records {
		decoded, err := unmarshalStringMap(record.PropertiesJSON)
		if err != nil {
			return nil, err
		}
		if containsAllProperties(decoded, properties) {
			out = append(out, record.ID)
		}
	}
	return out, nil
}

func (s *GormGraphStore) GetPolicyClasses() ([]int64, error) {
	records, err := s.policyStore.repositories.Nodes().ListByType(s.db(), node.PC.String())
	if err != nil {
		return nil, err
	}
	out := make([]int64, 0, len(records))
	for _, record := range records {
		out = append(out, record.ID)
	}
	return out, nil
}

func (s *GormGraphStore) GetAdjacentDescendants(id int64) ([]int64, error) {
	if exists, err := s.NodeExistsByID(id); err != nil {
		return nil, err
	} else if !exists {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	assignments, err := s.policyStore.repositories.Assignments().List(s.db())
	if err != nil {
		return nil, err
	}
	out := []int64{}
	for _, assignment := range assignments {
		if assignment.StartID == id {
			out = append(out, assignment.EndID)
		}
	}
	return out, nil
}

func (s *GormGraphStore) GetAdjacentAscendants(id int64) ([]int64, error) {
	if exists, err := s.NodeExistsByID(id); err != nil {
		return nil, err
	} else if !exists {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	assignments, err := s.policyStore.repositories.Assignments().List(s.db())
	if err != nil {
		return nil, err
	}
	out := []int64{}
	for _, assignment := range assignments {
		if assignment.EndID == id {
			out = append(out, assignment.StartID)
		}
	}
	return out, nil
}

func (s *GormGraphStore) GetAssociationsWithSource(uaID int64) ([]papgraph.Association, error) {
	if exists, err := s.NodeExistsByID(uaID); err != nil {
		return nil, err
	} else if !exists {
		return nil, exception.NewNodeDoesNotExistExceptionByID(uaID)
	}
	records, err := s.policyStore.repositories.Associations().ListBySource(s.db(), uaID)
	if err != nil {
		return nil, err
	}
	out := make([]papgraph.Association, 0, len(records))
	for _, record := range records {
		association, err := buildAssociation(record)
		if err != nil {
			return nil, err
		}
		out = append(out, association)
	}
	return out, nil
}

func (s *GormGraphStore) GetAssociationsWithTarget(targetID int64) ([]papgraph.Association, error) {
	if exists, err := s.NodeExistsByID(targetID); err != nil {
		return nil, err
	} else if !exists {
		return nil, exception.NewNodeDoesNotExistExceptionByID(targetID)
	}
	records, err := s.policyStore.repositories.Associations().ListByTarget(s.db(), targetID)
	if err != nil {
		return nil, err
	}
	out := make([]papgraph.Association, 0, len(records))
	for _, record := range records {
		association, err := buildAssociation(record)
		if err != nil {
			return nil, err
		}
		out = append(out, association)
	}
	return out, nil
}

func (s *GormGraphStore) GetPolicyClassDescendants(id int64) ([]int64, error) {
	return s.collectDescendantsByTypes(id, node.PC)
}

func (s *GormGraphStore) GetAttributeDescendants(id int64) ([]int64, error) {
	return s.collectDescendantsByTypes(id, node.UA, node.OA)
}

func (s *GormGraphStore) GetDescendantSubgraph(id int64) (subgraph.Subgraph, error) {
	n, err := s.GetNodeByID(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	descendants, err := s.GetAdjacentDescendants(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	childSubgraphs := make([]subgraph.Subgraph, 0, len(descendants))
	for _, descendant := range descendants {
		child, err := s.GetDescendantSubgraph(descendant)
		if err != nil {
			return subgraph.Subgraph{}, err
		}
		childSubgraphs = append(childSubgraphs, child)
	}
	return subgraph.NewSubgraph(n, childSubgraphs), nil
}

func (s *GormGraphStore) GetAscendantSubgraph(id int64) (subgraph.Subgraph, error) {
	n, err := s.GetNodeByID(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	ascendants, err := s.GetAdjacentAscendants(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	parentSubgraphs := make([]subgraph.Subgraph, 0, len(ascendants))
	for _, ascendant := range ascendants {
		parent, err := s.GetAscendantSubgraph(ascendant)
		if err != nil {
			return subgraph.Subgraph{}, err
		}
		parentSubgraphs = append(parentSubgraphs, parent)
	}
	return subgraph.NewSubgraph(n, parentSubgraphs), nil
}

func (s *GormGraphStore) IsAscendant(asc, dsc int64) (bool, error) {
	if asc == dsc {
		return true, nil
	}
	descendants, err := s.walkDescendants(asc)
	if err != nil {
		return false, err
	}
	return slices.Contains(descendants, dsc), nil
}

func (s *GormGraphStore) IsDescendant(asc, dsc int64) (bool, error) {
	if asc == dsc {
		return true, nil
	}
	return s.IsAscendant(asc, dsc)
}

func (s *GormGraphStore) collectDescendantsByTypes(id int64, allowed ...node.NodeType) ([]int64, error) {
	results := map[int64]struct{}{}
	walker := papdag.NewDepthFirstGraphWalker(s.GetAdjacentDescendants)
	walker.WithVisitor(func(visited int64) error {
		n, err := s.GetNodeByID(visited)
		if err != nil {
			return err
		}
		for _, allowedType := range allowed {
			if n.GetType() == allowedType {
				results[visited] = struct{}{}
			}
		}
		return nil
	})
	if err := walker.Walk(id); err != nil {
		return nil, err
	}
	delete(results, id)
	return mapKeys(results), nil
}

func (s *GormGraphStore) walkDescendants(id int64) ([]int64, error) {
	results := map[int64]struct{}{}
	walker := papdag.NewDepthFirstGraphWalker(s.GetAdjacentDescendants)
	walker.WithVisitor(func(visited int64) error {
		results[visited] = struct{}{}
		return nil
	})
	if err := walker.Walk(id); err != nil {
		return nil, err
	}
	delete(results, id)
	return mapKeys(results), nil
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

func mapKeys(values map[int64]struct{}) []int64 {
	out := make([]int64, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	slices.Sort(out)
	return out
}

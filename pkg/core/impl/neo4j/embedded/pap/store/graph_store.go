package store

import (
	"slices"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
	neo4j "github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

type Neo4jEmbeddedGraphStore struct {
	txHandler *TxHandler
}

func (s *Neo4jEmbeddedGraphStore) BeginTx() error  { return s.txHandler.BeginTx() }
func (s *Neo4jEmbeddedGraphStore) Commit() error   { return s.txHandler.Commit() }
func (s *Neo4jEmbeddedGraphStore) Rollback() error { return s.txHandler.Rollback() }

func (s *Neo4jEmbeddedGraphStore) CreateNode(id int64, name string, typ node.NodeType) error {
	query := "CREATE (n:Node:" + TypeToLabel(typ) + " {id: $id, name: $name})"
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(query, map[string]any{"id": id, "name": name})
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedGraphStore) DeleteNode(id int64) error {
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run("MATCH (n:Node {id: $id}) DETACH DELETE n", map[string]any{"id": id})
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedGraphStore) SetNodeProperties(id int64, properties map[string]string) error {
	n, err := s.GetNodeByID(id)
	if err != nil {
		return err
	}
	params := map[string]any{
		"id":    id,
		"props": toNodeProperties(id, n.GetName(), properties),
	}
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run("MATCH (n:Node {id: $id}) SET n = $props", params)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedGraphStore) CreateAssignment(start, end int64) error {
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(
			"MATCH (a:Node {id: $start}), (b:Node {id: $end}) MERGE (a)-[:ASSIGNED_TO]->(b)",
			map[string]any{"start": start, "end": end},
		)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedGraphStore) DeleteAssignment(start, end int64) error {
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(
			"MATCH (:Node {id: $start})-[r:ASSIGNED_TO]->(:Node {id: $end}) DELETE r",
			map[string]any{"start": start, "end": end},
		)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedGraphStore) CreateAssociation(ua, target int64, arset accessright.AccessRightSet) error {
	values := make([]string, 0, len(arset))
	for value := range arset {
		values = append(values, value)
	}
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(
			"MATCH (a:Node {id: $source}), (b:Node {id: $target}) MERGE (a)-[r:ASSOCIATED_WITH]->(b) SET r.arset = $arset",
			map[string]any{"source": ua, "target": target, "arset": values},
		)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedGraphStore) DeleteAssociation(ua, target int64) error {
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(
			"MATCH (:Node {id: $source})-[r:ASSOCIATED_WITH]->(:Node {id: $target}) DELETE r",
			map[string]any{"source": ua, "target": target},
		)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedGraphStore) GetNodeByID(id int64) (*node.Node, error) {
	var out *node.Node
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run(
			"MATCH (n:Node {id: $id}) RETURN {id: n.id, name: n.name, labels: labels(n), properties: properties(n)} AS n",
			map[string]any{"id": id},
		)
		if err != nil {
			return wrapNeo4jError(err)
		}
		if result.Next() {
			out, err = recordNode(result.Record(), "n")
			if err == nil {
				return nil
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	return out, nil
}

func (s *Neo4jEmbeddedGraphStore) GetNodeByName(name string) (*node.Node, error) {
	var out *node.Node
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run(
			"MATCH (n:Node {name: $name}) RETURN {id: n.id, name: n.name, labels: labels(n), properties: properties(n)} AS n",
			map[string]any{"name": name},
		)
		if err != nil {
			return wrapNeo4jError(err)
		}
		if result.Next() {
			out, err = recordNode(result.Record(), "n")
			return err
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, exception.NewNodeDoesNotExistException(name)
	}
	return out, nil
}

func (s *Neo4jEmbeddedGraphStore) NodeExistsByID(id int64) (bool, error) {
	var exists bool
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Node {id: $id}) RETURN count(n) > 0 AS exists", map[string]any{"id": id})
		if err != nil {
			return wrapNeo4jError(err)
		}
		if result.Next() {
			value, _ := result.Record().Get("exists")
			exists, _ = value.(bool)
		}
		return nil
	})
	return exists, err
}

func (s *Neo4jEmbeddedGraphStore) NodeExistsByName(name string) (bool, error) {
	var exists bool
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Node {name: $name}) RETURN count(n) > 0 AS exists", map[string]any{"name": name})
		if err != nil {
			return wrapNeo4jError(err)
		}
		if result.Next() {
			value, _ := result.Record().Get("exists")
			exists, _ = value.(bool)
		}
		return nil
	})
	return exists, err
}

func (s *Neo4jEmbeddedGraphStore) Search(typ node.NodeType, properties map[string]string) ([]int64, error) {
	label := "Node"
	if typ != node.ANY {
		label = TypeToLabel(typ)
	}
	out := []int64{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run(
			"MATCH (n:"+label+") RETURN {id: n.id, name: n.name, labels: labels(n), properties: properties(n)} AS n",
			nil,
		)
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			n, err := recordNode(result.Record(), "n")
			if err != nil {
				return err
			}
			if containsAllProperties(n.GetProperties(), properties) {
				out = append(out, n.GetID())
			}
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedGraphStore) GetPolicyClasses() ([]int64, error) {
	out := []int64{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Node:PC) RETURN n.id AS id", nil)
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			value, _ := result.Record().Get("id")
			id, err := int64Value(value)
			if err != nil {
				return err
			}
			out = append(out, id)
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedGraphStore) GetAdjacentDescendants(id int64) ([]int64, error) {
	if exists, err := s.NodeExistsByID(id); err != nil {
		return nil, err
	} else if !exists {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	out := []int64{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (:Node {id: $id})-[:ASSIGNED_TO]->(n:Node) RETURN n.id AS id", map[string]any{"id": id})
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			value, _ := result.Record().Get("id")
			childID, err := int64Value(value)
			if err != nil {
				return err
			}
			out = append(out, childID)
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedGraphStore) GetAdjacentAscendants(id int64) ([]int64, error) {
	if exists, err := s.NodeExistsByID(id); err != nil {
		return nil, err
	} else if !exists {
		return nil, exception.NewNodeDoesNotExistExceptionByID(id)
	}
	out := []int64{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Node)-[:ASSIGNED_TO]->(:Node {id: $id}) RETURN n.id AS id", map[string]any{"id": id})
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			value, _ := result.Record().Get("id")
			parentID, err := int64Value(value)
			if err != nil {
				return err
			}
			out = append(out, parentID)
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedGraphStore) GetAssociationsWithSource(uaID int64) ([]papgraph.Association, error) {
	if exists, err := s.NodeExistsByID(uaID); err != nil {
		return nil, err
	} else if !exists {
		return nil, exception.NewNodeDoesNotExistExceptionByID(uaID)
	}
	out := []papgraph.Association{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (:Node {id: $id})-[r:ASSOCIATED_WITH]->(n:Node) RETURN n.id AS target, r.arset AS arset", map[string]any{"id": uaID})
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			target, err := int64Value(result.Record().Values[0])
			if err != nil {
				return err
			}
			assoc, err := buildAssociation(uaID, target, result.Record().Values[1])
			if err != nil {
				return err
			}
			out = append(out, assoc)
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedGraphStore) GetAssociationsWithTarget(targetID int64) ([]papgraph.Association, error) {
	if exists, err := s.NodeExistsByID(targetID); err != nil {
		return nil, err
	} else if !exists {
		return nil, exception.NewNodeDoesNotExistExceptionByID(targetID)
	}
	out := []papgraph.Association{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Node)-[r:ASSOCIATED_WITH]->(:Node {id: $id}) RETURN n.id AS source, r.arset AS arset", map[string]any{"id": targetID})
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			source, err := int64Value(result.Record().Values[0])
			if err != nil {
				return err
			}
			assoc, err := buildAssociation(source, targetID, result.Record().Values[1])
			if err != nil {
				return err
			}
			out = append(out, assoc)
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedGraphStore) GetPolicyClassDescendants(id int64) ([]int64, error) {
	return s.collectDescendantsByTypes(id, node.PC)
}

func (s *Neo4jEmbeddedGraphStore) GetAttributeDescendants(id int64) ([]int64, error) {
	return s.collectDescendantsByTypes(id, node.UA, node.OA)
}

func (s *Neo4jEmbeddedGraphStore) GetDescendantSubgraph(id int64) (subgraph.Subgraph, error) {
	n, err := s.GetNodeByID(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	descendants, err := s.GetAdjacentDescendants(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	children := make([]subgraph.Subgraph, 0, len(descendants))
	for _, descendant := range descendants {
		child, err := s.GetDescendantSubgraph(descendant)
		if err != nil {
			return subgraph.Subgraph{}, err
		}
		children = append(children, child)
	}
	return subgraph.NewSubgraph(n, children), nil
}

func (s *Neo4jEmbeddedGraphStore) GetAscendantSubgraph(id int64) (subgraph.Subgraph, error) {
	n, err := s.GetNodeByID(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	ascendants, err := s.GetAdjacentAscendants(id)
	if err != nil {
		return subgraph.Subgraph{}, err
	}
	parents := make([]subgraph.Subgraph, 0, len(ascendants))
	for _, ascendant := range ascendants {
		parent, err := s.GetAscendantSubgraph(ascendant)
		if err != nil {
			return subgraph.Subgraph{}, err
		}
		parents = append(parents, parent)
	}
	return subgraph.NewSubgraph(n, parents), nil
}

func (s *Neo4jEmbeddedGraphStore) IsAscendant(asc, dsc int64) (bool, error) {
	if asc == dsc {
		return true, nil
	}
	descendants, err := s.walkDescendants(asc)
	if err != nil {
		return false, err
	}
	return slices.Contains(descendants, dsc), nil
}

func (s *Neo4jEmbeddedGraphStore) IsDescendant(asc, dsc int64) (bool, error) {
	if asc == dsc {
		return true, nil
	}
	return s.IsAscendant(asc, dsc)
}

func (s *Neo4jEmbeddedGraphStore) collectDescendantsByTypes(id int64, allowed ...node.NodeType) ([]int64, error) {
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
	return idsToInt64Slice(results), nil
}

func (s *Neo4jEmbeddedGraphStore) walkDescendants(id int64) ([]int64, error) {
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
	return idsToInt64Slice(results), nil
}

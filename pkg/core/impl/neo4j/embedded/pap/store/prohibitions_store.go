package store

import (
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	neo4j "github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

type Neo4jEmbeddedProhibitionsStore struct {
	txHandler *TxHandler
}

func (s *Neo4jEmbeddedProhibitionsStore) BeginTx() error  { return s.txHandler.BeginTx() }
func (s *Neo4jEmbeddedProhibitionsStore) Commit() error   { return s.txHandler.Commit() }
func (s *Neo4jEmbeddedProhibitionsStore) Rollback() error { return s.txHandler.Rollback() }

func (s *Neo4jEmbeddedProhibitionsStore) CreateNodeProhibition(name string, nodeID int64, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	return s.createProhibition(name, nodeID, "", arset, inclusionSet, exclusionSet, isConjunctive)
}

func (s *Neo4jEmbeddedProhibitionsStore) CreateProcessProhibition(name string, userID int64, process string, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	return s.createProhibition(name, userID, process, arset, inclusionSet, exclusionSet, isConjunctive)
}

func (s *Neo4jEmbeddedProhibitionsStore) createProhibition(name string, nodeID int64, process string, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	values := make([]string, 0, len(arset))
	for value := range arset {
		values = append(values, value)
	}
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(
			"CREATE (n:Prohibition {name: $name, node_id: $nodeID, process: $process, arset: $arset, inclusion_set: $inclusionSet, exclusion_set: $exclusionSet, is_conjunctive: $isConjunctive})",
			map[string]any{
				"name":          name,
				"nodeID":        nodeID,
				"process":       process,
				"arset":         values,
				"inclusionSet":  idsToInt64Slice(inclusionSet),
				"exclusionSet":  idsToInt64Slice(exclusionSet),
				"isConjunctive": isConjunctive,
			},
		)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedProhibitionsStore) DeleteProhibition(name string) error {
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run("MATCH (n:Prohibition {name: $name}) DETACH DELETE n", map[string]any{"name": name})
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedProhibitionsStore) GetAllProhibitions() ([]prohibition.Prohibition, error) {
	return s.listProhibitions("MATCH (n:Prohibition) RETURN n.name AS name, n.node_id AS nodeID, n.process AS process, n.arset AS arset, n.inclusion_set AS inclusionSet, n.exclusion_set AS exclusionSet, n.is_conjunctive AS isConjunctive", nil)
}

func (s *Neo4jEmbeddedProhibitionsStore) GetNodeProhibitions(nodeID int64) ([]prohibition.Prohibition, error) {
	return s.listProhibitions("MATCH (n:Prohibition {node_id: $nodeID}) WHERE coalesce(n.process, '') = '' RETURN n.name AS name, n.node_id AS nodeID, n.process AS process, n.arset AS arset, n.inclusion_set AS inclusionSet, n.exclusion_set AS exclusionSet, n.is_conjunctive AS isConjunctive", map[string]any{"nodeID": nodeID})
}

func (s *Neo4jEmbeddedProhibitionsStore) GetProcessProhibitions(process string) ([]prohibition.Prohibition, error) {
	return s.listProhibitions("MATCH (n:Prohibition {process: $process}) RETURN n.name AS name, n.node_id AS nodeID, n.process AS process, n.arset AS arset, n.inclusion_set AS inclusionSet, n.exclusion_set AS exclusionSet, n.is_conjunctive AS isConjunctive", map[string]any{"process": process})
}

func (s *Neo4jEmbeddedProhibitionsStore) GetProhibition(name string) (*prohibition.Prohibition, error) {
	items, err := s.listProhibitions("MATCH (n:Prohibition {name: $name}) RETURN n.name AS name, n.node_id AS nodeID, n.process AS process, n.arset AS arset, n.inclusion_set AS inclusionSet, n.exclusion_set AS exclusionSet, n.is_conjunctive AS isConjunctive", map[string]any{"name": name})
	if err != nil || len(items) == 0 {
		return nil, err
	}
	return &items[0], nil
}

func (s *Neo4jEmbeddedProhibitionsStore) ProhibitionExists(name string) (bool, error) {
	var exists bool
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Prohibition {name: $name}) RETURN count(n) > 0 AS exists", map[string]any{"name": name})
		if err != nil {
			return wrapNeo4jError(err)
		}
		if result.Next() {
			exists, _ = result.Record().Values[0].(bool)
		}
		return nil
	})
	return exists, err
}

func (s *Neo4jEmbeddedProhibitionsStore) listProhibitions(query string, params map[string]any) ([]prohibition.Prohibition, error) {
	out := []prohibition.Prohibition{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run(query, params)
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			nodeID, err := int64Value(result.Record().Values[1])
			if err != nil {
				return err
			}
			process := ""
			if result.Record().Values[2] != nil {
				process = result.Record().Values[2].(string)
			}
			arset, err := accessRightSetValue(result.Record().Values[3])
			if err != nil {
				return err
			}
			inclusionSlice, err := int64ListValue(result.Record().Values[4])
			if err != nil {
				return err
			}
			exclusionSlice, err := int64ListValue(result.Record().Values[5])
			if err != nil {
				return err
			}
			isConjunctive, _ := result.Record().Values[6].(bool)
			name := result.Record().Values[0].(string)
			if process == "" {
				out = append(out, *prohibition.NewNodeProhibition(name, nodeID, arset, int64SliceToSet(inclusionSlice), int64SliceToSet(exclusionSlice), isConjunctive).Prohibition)
			} else {
				out = append(out, *prohibition.NewProcessProhibition(name, nodeID, process, arset, int64SliceToSet(inclusionSlice), int64SliceToSet(exclusionSlice), isConjunctive).Prohibition)
			}
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func int64ListValue(value any) ([]int64, error) {
	switch v := value.(type) {
	case []int64:
		return append([]int64{}, v...), nil
	case []any:
		out := make([]int64, 0, len(v))
		for _, item := range v {
			n, err := int64Value(item)
			if err != nil {
				return nil, err
			}
			out = append(out, n)
		}
		return out, nil
	default:
		return nil, nil
	}
}

package store

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/common/artifact"
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	neo4j "github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

const resourceAccessRightsNodeName = "resource_access_rights"

type Neo4jEmbeddedOperationsStore struct {
	txHandler      *TxHandler
	operationCodec artifact.Codec[any]
}

func (s *Neo4jEmbeddedOperationsStore) BeginTx() error  { return s.txHandler.BeginTx() }
func (s *Neo4jEmbeddedOperationsStore) Commit() error   { return s.txHandler.Commit() }
func (s *Neo4jEmbeddedOperationsStore) Rollback() error { return s.txHandler.Rollback() }

func (s *Neo4jEmbeddedOperationsStore) SetResourceAccessRights(resourceAccessRights accessright.AccessRightSet) error {
	values := make([]string, 0, len(resourceAccessRights))
	for value := range resourceAccessRights {
		values = append(values, value)
	}
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(
			"MERGE (n:ResourceAccessRights {name: $name}) SET n.data = $data",
			map[string]any{"name": resourceAccessRightsNodeName, "data": values},
		)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedOperationsStore) CreateOperation(op any) error {
	named, ok := op.(interface{ GetName() string })
	if !ok {
		return exception.WrapPMException(fmt.Errorf("operation %T does not expose GetName()", op))
	}
	data, err := s.operationCodec.Encode(op)
	if err != nil {
		return err
	}
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(
			"CREATE (n:AdminOp {name: $name, data: $data, artifact_format: $format})",
			map[string]any{"name": named.GetName(), "data": data, "format": s.operationCodec.Format()},
		)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedOperationsStore) DeleteOperation(name string) error {
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run("MATCH (n:AdminOp {name: $name}) DETACH DELETE n", map[string]any{"name": name})
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedOperationsStore) GetResourceAccessRights() (accessright.AccessRightSet, error) {
	out := accessright.New()
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:ResourceAccessRights {name: $name}) RETURN n.data AS data", map[string]any{"name": resourceAccessRightsNodeName})
		if err != nil {
			return wrapNeo4jError(err)
		}
		if result.Next() {
			out, err = accessRightSetValue(result.Record().Values[0])
			return err
		}
		return nil
	})
	return out, err
}

func (s *Neo4jEmbeddedOperationsStore) GetOperations() ([]any, error) {
	out := []any{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:AdminOp) RETURN n.data AS data, n.artifact_format AS format", nil)
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			if fmt.Sprint(result.Record().Values[1]) != s.operationCodec.Format() {
				return exception.NewPMException("operation artifact format mismatch")
			}
			value, err := s.operationCodec.Decode(fmt.Sprint(result.Record().Values[0]))
			if err != nil {
				return err
			}
			out = append(out, value)
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedOperationsStore) GetOperationNames() ([]string, error) {
	out := []string{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:AdminOp) RETURN n.name AS name", nil)
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			out = append(out, fmt.Sprint(result.Record().Values[0]))
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedOperationsStore) GetOperation(name string) (any, error) {
	var out any
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:AdminOp {name: $name}) RETURN n.data AS data, n.artifact_format AS format", map[string]any{"name": name})
		if err != nil {
			return wrapNeo4jError(err)
		}
		if result.Next() {
			if fmt.Sprint(result.Record().Values[1]) != s.operationCodec.Format() {
				return exception.NewPMException("operation artifact format mismatch")
			}
			out, err = s.operationCodec.Decode(fmt.Sprint(result.Record().Values[0]))
			return err
		}
		return nil
	})
	return out, err
}

func (s *Neo4jEmbeddedOperationsStore) OperationExists(name string) (bool, error) {
	var exists bool
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:AdminOp {name: $name}) RETURN count(n) > 0 AS exists", map[string]any{"name": name})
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

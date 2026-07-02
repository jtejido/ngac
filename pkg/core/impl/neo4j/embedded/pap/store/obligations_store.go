package store

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/common/artifact"
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obresp "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	neo4j "github.com/neo4j/neo4j-go-driver/v4/neo4j"
)

type Neo4jEmbeddedObligationsStore struct {
	txHandler       *TxHandler
	graph           *Neo4jEmbeddedGraphStore
	obligationCodec artifact.Codec[obligation.Obligation]
}

func (s *Neo4jEmbeddedObligationsStore) BeginTx() error  { return s.txHandler.BeginTx() }
func (s *Neo4jEmbeddedObligationsStore) Commit() error   { return s.txHandler.Commit() }
func (s *Neo4jEmbeddedObligationsStore) Rollback() error { return s.txHandler.Rollback() }

func (s *Neo4jEmbeddedObligationsStore) CreateObligation(author policyctx.NodeUserContext, name string, eventPattern obevent.EventPattern, obligationResponse obresp.ObligationResponse) error {
	ids, err := author.ResolveNodeIDs(s.graph)
	if err != nil {
		return err
	}
	if len(ids) != 1 {
		return exception.NewPMException("obligation author must resolve to exactly one node")
	}
	item := obligation.NewObligation(author, name, eventPattern, obligationResponse)
	data, err := s.obligationCodec.Encode(item)
	if err != nil {
		return err
	}
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run(
			"CREATE (n:Obligation {name: $name, author_node_id: $authorNodeID, data: $data, artifact_format: $format})",
			map[string]any{"name": name, "authorNodeID": ids[0], "data": data, "format": s.obligationCodec.Format()},
		)
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedObligationsStore) DeleteObligation(name string) error {
	return s.txHandler.Run(func(tx neo4j.Transaction) error {
		_, err := tx.Run("MATCH (n:Obligation {name: $name}) DETACH DELETE n", map[string]any{"name": name})
		return wrapNeo4jError(err)
	})
}

func (s *Neo4jEmbeddedObligationsStore) GetObligations() ([]obligation.Obligation, error) {
	out := []obligation.Obligation{}
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Obligation) RETURN n.data AS data, n.artifact_format AS format", nil)
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			if fmt.Sprint(result.Record().Values[1]) != s.obligationCodec.Format() {
				return exception.NewPMException("obligation artifact format mismatch")
			}
			value, err := s.obligationCodec.Decode(fmt.Sprint(result.Record().Values[0]))
			if err != nil {
				return err
			}
			out = append(out, value)
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

func (s *Neo4jEmbeddedObligationsStore) ObligationExists(name string) (bool, error) {
	var exists bool
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Obligation {name: $name}) RETURN count(n) > 0 AS exists", map[string]any{"name": name})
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

func (s *Neo4jEmbeddedObligationsStore) GetObligation(name string) (*obligation.Obligation, error) {
	var out *obligation.Obligation
	err := s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Obligation {name: $name}) RETURN n.data AS data, n.artifact_format AS format", map[string]any{"name": name})
		if err != nil {
			return wrapNeo4jError(err)
		}
		if result.Next() {
			if fmt.Sprint(result.Record().Values[1]) != s.obligationCodec.Format() {
				return exception.NewPMException("obligation artifact format mismatch")
			}
			value, err := s.obligationCodec.Decode(fmt.Sprint(result.Record().Values[0]))
			if err != nil {
				return err
			}
			out = &value
		}
		return nil
	})
	return out, err
}

func (s *Neo4jEmbeddedObligationsStore) GetObligationsWithAuthor(authorCtx policyctx.NodeUserContext) ([]obligation.Obligation, error) {
	ids, err := authorCtx.ResolveNodeIDs(s.graph)
	if err != nil {
		return nil, err
	}
	if len(ids) != 1 {
		return nil, exception.NewPMException("obligation author must resolve to exactly one node")
	}
	out := []obligation.Obligation{}
	err = s.txHandler.Run(func(tx neo4j.Transaction) error {
		result, err := tx.Run("MATCH (n:Obligation {author_node_id: $id}) RETURN n.data AS data, n.artifact_format AS format", map[string]any{"id": ids[0]})
		if err != nil {
			return wrapNeo4jError(err)
		}
		for result.Next() {
			if fmt.Sprint(result.Record().Values[1]) != s.obligationCodec.Format() {
				return exception.NewPMException("obligation artifact format mismatch")
			}
			value, err := s.obligationCodec.Decode(fmt.Sprint(result.Record().Values[0]))
			if err != nil {
				return err
			}
			out = append(out, value)
		}
		return wrapNeo4jError(result.Err())
	})
	return out, err
}

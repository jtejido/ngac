package modification

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	prohibitionop "github.com/jtejido/ngac/pkg/core/pap/operation/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/query"
)

type ProhibitionsModificationAdjudicator struct {
	exec              OperationExecutor
	prohibitionsQuery query.ProhibitionsQuery
}

func NewProhibitionsModificationAdjudicator(executor OperationExecutor, prohibitionsQuery query.ProhibitionsQuery) ProhibitionsModificationAdjudicator {
	return ProhibitionsModificationAdjudicator{exec: executor, prohibitionsQuery: prohibitionsQuery}
}

func (m ProhibitionsModificationAdjudicator) CreateNodeProhibition(name string, nodeID int64, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	_, err := m.exec(prohibitionop.NewCreateNodeProhibitionOp(), map[string]any{
		"name":           name,
		"node_id":        nodeID,
		"arset":          setToSlice(accessRightSet),
		"inclusion_set":  idsFromSet(inclusionSet),
		"exclusion_set":  idsFromSet(exclusionSet),
		"is_conjunctive": isConjunctive,
	})
	return err
}

func (m ProhibitionsModificationAdjudicator) CreateProcessProhibition(name string, userID int64, process string, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	_, err := m.exec(prohibitionop.NewCreateProcessProhibitionOp(), map[string]any{
		"name":           name,
		"user_id":        userID,
		"process":        process,
		"arset":          setToSlice(accessRightSet),
		"inclusion_set":  idsFromSet(inclusionSet),
		"exclusion_set":  idsFromSet(exclusionSet),
		"is_conjunctive": isConjunctive,
	})
	return err
}

func (m ProhibitionsModificationAdjudicator) DeleteProhibition(name string) error {
	prohibitionValue, err := m.prohibitionsQuery.GetProhibition(name)
	if err != nil {
		return err
	}
	nodeID, ok := prohibitionValue.SubjectNodeID()
	if !ok {
		nodeID, ok = prohibitionValue.SubjectUserID()
	}
	if !ok {
		nodeID = 0
	}
	_, err = m.exec(prohibitionop.NewDeleteProhibitionOp(), map[string]any{
		"name":          name,
		"node_id":       nodeID,
		"inclusion_set": idsFromSet(prohibitionValue.Inclusions()),
		"exclusion_set": idsFromSet(prohibitionValue.Exclusions()),
	})
	return err
}

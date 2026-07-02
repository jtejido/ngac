package store

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type TxCmd interface {
	TxRollbackSupport
}

type SetResourceOperationsTxCmd struct {
	oldAccessRights accessright.AccessRightSet
}

func (c SetResourceOperationsTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.operations.SetResourceAccessRights(c.oldAccessRights)
}

type CreateNodeTxCmd struct{ id int64 }

func (c CreateNodeTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.graph.DeleteNode(c.id)
}

type SetNodePropertiesTxCmd struct {
	id            int64
	oldProperties map[string]string
}

func (c SetNodePropertiesTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.graph.SetNodeProperties(c.id, c.oldProperties)
}

type DeleteNodeTxCmd struct {
	id           int64
	nodeToDelete *node.Node
	descendants  []int64
}

func (c DeleteNodeTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	if err := memoryPolicyStore.graph.CreateNode(c.id, c.nodeToDelete.GetName(), c.nodeToDelete.GetType()); err != nil {
		return err
	}
	for _, descendant := range c.descendants {
		if err := memoryPolicyStore.graph.CreateAssignment(c.id, descendant); err != nil {
			return err
		}
	}
	return memoryPolicyStore.graph.SetNodeProperties(c.id, c.nodeToDelete.GetProperties())
}

type CreateAssignmentTxCmd struct {
	ascendant, descendant int64
}

func (c CreateAssignmentTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.graph.DeleteAssignment(c.ascendant, c.descendant)
}

type DeleteAssignmentTxCmd struct {
	ascendant, descendant int64
}

func (c DeleteAssignmentTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.graph.CreateAssignment(c.ascendant, c.descendant)
}

type CreateAssociationTxCmd struct {
	source, target int64
}

func (c CreateAssociationTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.graph.DeleteAssociation(c.source, c.target)
}

type DeleteAssociationTxCmd struct {
	ua, target     int64
	accessRightSet accessright.AccessRightSet
}

func (c DeleteAssociationTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.graph.CreateAssociation(c.ua, c.target, c.accessRightSet)
}

type CreateProhibitionTxCmd struct {
	prohibition prohibition.Prohibition
}

func (c CreateProhibitionTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.prohibitions.DeleteProhibition(prohibitionName(c.prohibition))
}

type DeleteProhibitionTxCmd struct {
	prohibitionToDelete prohibition.Prohibition
	nodeID              *int64
	userID              *int64
	process             string
}

func (c DeleteProhibitionTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	if c.nodeID != nil {
		return memoryPolicyStore.prohibitions.CreateNodeProhibition(c.prohibitionToDelete.Name, *c.nodeID, c.prohibitionToDelete.AccessRightSet, c.prohibitionToDelete.InclusionSet, c.prohibitionToDelete.ExclusionSet, c.prohibitionToDelete.IsConjunctive)
	}
	if c.userID != nil {
		return memoryPolicyStore.prohibitions.CreateProcessProhibition(c.prohibitionToDelete.Name, *c.userID, c.process, c.prohibitionToDelete.AccessRightSet, c.prohibitionToDelete.InclusionSet, c.prohibitionToDelete.ExclusionSet, c.prohibitionToDelete.IsConjunctive)
	}
	return nil
}

type CreateObligationTxCmd struct {
	obligation obligation.Obligation
}

func (c CreateObligationTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.obligations.DeleteObligation(c.obligation.Name())
}

type DeleteObligationTxCmd struct {
	obligationToDelete obligation.Obligation
}

func (c DeleteObligationTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.obligations.CreateObligation(
		c.obligationToDelete.Author(),
		c.obligationToDelete.Name(),
		c.obligationToDelete.EventPattern(),
		c.obligationToDelete.Response(),
	)
}

type CreateOperationTxCmd struct {
	operation any
}

func (c CreateOperationTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	name, _ := operationName(c.operation)
	return memoryPolicyStore.operations.DeleteOperation(name)
}

type DeleteOperationTxCmd struct {
	operation any
}

func (c DeleteOperationTxCmd) Rollback(memoryPolicyStore *MemoryPolicyStore) error {
	return memoryPolicyStore.operations.CreateOperation(c.operation)
}

package modification

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
)

type OperationsModificationAdjudicator struct {
	exec OperationExecutor
}

func NewOperationsModificationAdjudicator(executor OperationExecutor) OperationsModificationAdjudicator {
	return OperationsModificationAdjudicator{exec: executor}
}

func (m OperationsModificationAdjudicator) SetResourceAccessRights(resourceAccessRights accessright.AccessRightSet) error {
	_, err := m.exec(operationops.NewSetResourceAccessRightsOp(), map[string]any{"arset": setToSlice(resourceAccessRights)})
	return err
}

func (m OperationsModificationAdjudicator) CreateOperation(op any) error {
	_, err := m.exec(operationops.NewCreateOperationOp(), map[string]any{"operation": op})
	return err
}

func (m OperationsModificationAdjudicator) DeleteOperation(name string) error {
	_, err := m.exec(operationops.NewDeleteOperationOp(), map[string]any{"name": name})
	return err
}

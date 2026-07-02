package query

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/opreg"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type pluginOperationRegistry interface {
	GetOperationNames() []string
	GetOperationsListAny() []any
	GetOperationAny(name string) (any, error)
	PluginExists(name string) bool
}

type OperationsQuerier struct {
	Querier
	pluginRegistry pluginOperationRegistry
}

func NewOperationsQuerier(policyStore store.PolicyStore, pluginRegistry pluginOperationRegistry) OperationsQuerier {
	return OperationsQuerier{Querier: NewQuerier(policyStore), pluginRegistry: pluginRegistry}
}

func (q OperationsQuerier) GetResourceAccessRights() (accessright.AccessRightSet, error) {
	return q.store.Operations().GetResourceAccessRights()
}

func (q OperationsQuerier) GetOperations() ([]any, error) {
	operations, err := q.store.Operations().GetOperations()
	if err != nil {
		return nil, err
	}
	for _, adminOp := range opreg.GetAdminOperations() {
		operations = append(operations, adminOp)
	}
	if q.pluginRegistry == nil {
		return operations, nil
	}
	for _, pluginOp := range q.pluginRegistry.GetOperationsListAny() {
		operations = append(operations, pluginOp)
	}
	return operations, nil
}

func (q OperationsQuerier) GetOperationNames() ([]string, error) {
	operationNames, err := q.store.Operations().GetOperationNames()
	if err != nil {
		return nil, err
	}
	operationNames = append(operationNames, opreg.GetAdminOperationNames()...)
	if q.pluginRegistry == nil {
		return operationNames, nil
	}
	for _, name := range q.pluginRegistry.GetOperationNames() {
		operationNames = append(operationNames, name)
	}
	return operationNames, nil
}

func (q OperationsQuerier) GetOperation(name string) (any, error) {
	if q.pluginRegistry != nil && q.pluginRegistry.PluginExists(name) {
		return q.pluginRegistry.GetOperationAny(name)
	}
	if opreg.IsAdminOperation(name) {
		if op, ok := opreg.GetAdminOperation(name); ok {
			return op, nil
		}
		return nil, exception.NewOperationDoesNotExistException(name)
	}
	exists, err := q.store.Operations().OperationExists(name)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, exception.NewOperationDoesNotExistException(name)
	}
	return q.store.Operations().GetOperation(name)
}

func (q OperationsQuerier) OperationExists(name string) (bool, error) {
	if q.pluginRegistry != nil && q.pluginRegistry.PluginExists(name) {
		return true, nil
	}
	if opreg.IsAdminOperation(name) {
		return true, nil
	}
	return q.store.Operations().OperationExists(name)
}

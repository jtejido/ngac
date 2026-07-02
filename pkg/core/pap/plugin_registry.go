package pap

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/query"
)

type PluginRegistry struct {
	operationsQuery query.OperationsQuery
	operations      map[string]operation.Op
}

func NewPluginRegistry() *PluginRegistry {
	return &PluginRegistry{
		operations: map[string]operation.Op{},
	}
}

func (r *PluginRegistry) setOperationsQuery(operationsQuery query.OperationsQuery) {
	r.operationsQuery = operationsQuery
}

func (r *PluginRegistry) GetOperations() map[string]operation.Op {
	out := make(map[string]operation.Op, len(r.operations))
	for name, op := range r.operations {
		out[name] = op
	}
	return out
}

func (r *PluginRegistry) GetOperationsList() []operation.Op {
	out := make([]operation.Op, 0, len(r.operations))
	for _, op := range r.operations {
		out = append(out, op)
	}
	return out
}

func (r *PluginRegistry) GetOperationNames() []string {
	out := make([]string, 0, len(r.operations))
	for name := range r.operations {
		out = append(out, name)
	}
	return out
}

func (r *PluginRegistry) GetOperationsListAny() []any {
	out := make([]any, 0, len(r.operations))
	for _, op := range r.operations {
		out = append(out, op)
	}
	return out
}

func (r *PluginRegistry) GetOperation(name string) (operation.Op, error) {
	op, ok := r.operations[name]
	if !ok {
		return nil, exception.NewOperationDoesNotExistException(name)
	}
	return op, nil
}

func (r *PluginRegistry) GetOperationAny(name string) (any, error) {
	return r.GetOperation(name)
}

func (r *PluginRegistry) AddOperation(op operation.Op) error {
	name := op.GetName()
	if r.operationsQuery != nil {
		exists, err := r.operationsQuery.OperationExists(name)
		if err != nil {
			return err
		}
		if exists {
			return exception.NewOperationExistsException(name)
		}
	}
	if r.PluginExists(name) {
		return exception.NewOperationExistsException(name)
	}
	r.operations[name] = op
	return nil
}

func (r *PluginRegistry) RemoveOperation(name string) {
	delete(r.operations, name)
}

func (r *PluginRegistry) PluginExists(pluginName string) bool {
	_, ok := r.operations[pluginName]
	return ok
}

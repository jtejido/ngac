package operation

import (
	"fmt"
	"reflect"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type OperationStatement struct {
	op coreop.Op
}

func NewOperationStatement(op coreop.Op) OperationStatement {
	return OperationStatement{op: op}
}

func (s OperationStatement) Op() coreop.Op {
	return s.op
}

func (s OperationStatement) ExecutePrepared(ctx any, papValue any, args arg.Args) (result.VoidResult, error) {
	execCtx, ok := ctx.(*pmlcontext.ExecutionContext)
	if !ok {
		return result.VoidResult{}, fmt.Errorf("invalid execution context %T", ctx)
	}
	papInstance, ok := papValue.(pap.Runtime)
	if !ok {
		return result.VoidResult{}, fmt.Errorf("invalid pap %T", papValue)
	}
	if rawPAP, ok := papValue.(*pap.PAP); ok {
		if _, err := s.op.Execute(rawPAP, execCtx.Author(), args); err != nil {
			return result.VoidResult{}, err
		}
		return result.VoidResult{}, nil
	}
	if _, err := papInstance.ExecuteOperation(s.op, execCtx.Author(), args); err != nil {
		return result.VoidResult{}, err
	}
	return result.VoidResult{}, nil
}

func resolveNodeIDByName(papInstance pap.Runtime, name string) (int64, error) {
	node, err := papInstance.Query().Graph().GetNodeByName(name)
	if err != nil {
		return 0, err
	}
	return node.GetID(), nil
}

func resolveNodeIDsByNameList(papInstance pap.Runtime, names []string) ([]int64, error) {
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		id, err := resolveNodeIDByName(papInstance, name)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func stringSliceValue(value any) ([]string, error) {
	if names, ok := value.([]string); ok {
		return names, nil
	}

	rv := reflect.ValueOf(value)
	if !rv.IsValid() {
		return nil, fmt.Errorf("invalid list value %T", value)
	}
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, fmt.Errorf("invalid list value %T", value)
	}

	out := make([]string, 0, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		item := rv.Index(i).Interface()
		name, ok := item.(string)
		if !ok {
			return nil, fmt.Errorf("invalid list item %T, want string", item)
		}
		out = append(out, name)
	}
	return out, nil
}

func nodeExistsByName(papInstance pap.Runtime, name string) (bool, error) {
	return papInstance.Query().Graph().NodeExistsByName(name)
}

func nodeTypeString(nodeType commonnode.NodeType) string {
	switch nodeType {
	case commonnode.OA:
		return "OA"
	case commonnode.UA:
		return "UA"
	case commonnode.U:
		return "U"
	case commonnode.O:
		return "O"
	case commonnode.PC:
		return "PC"
	default:
		return nodeType.String()
	}
}

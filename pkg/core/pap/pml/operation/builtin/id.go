package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type ID struct {
	coreop.QueryOperation
}

func NewID() *ID {
	op := &ID{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("id", typepkg.LONG_TYPE, []param.FormalParameter{nodeNameParam}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		name, err := args.Get(nodeNameParam)
		if err != nil {
			return nil, err
		}
		return p.Query().Graph().GetNodeID(name.(string))
	})
	return op
}

func (o *ID) ValidateArgs(rawArgs map[string]any) (arg.Args, error) {
	return o.QueryOperation.ValidateArgs(normalizeIDArgs(rawArgs))
}

func (o *ID) ValidateEventContextArgs(rawArgs map[string]any) (arg.Args, error) {
	return o.QueryOperation.ValidateEventContextArgs(normalizeIDArgs(rawArgs))
}

func normalizeIDArgs(rawArgs map[string]any) map[string]any {
	if rawArgs == nil {
		return nil
	}
	if _, ok := rawArgs["node_name"]; ok {
		return rawArgs
	}
	if value, ok := rawArgs["name"]; ok {
		cloned := make(map[string]any, len(rawArgs))
		for k, v := range rawArgs {
			cloned[k] = v
		}
		cloned["node_name"] = value
		delete(cloned, "name")
		return cloned
	}
	return rawArgs
}

package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type HasPropertyKey struct {
	coreop.QueryOperation
}

func NewHasPropertyKey() *HasPropertyKey {
	op := &HasPropertyKey{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("has_property_key", typepkg.BOOLEAN_TYPE, []param.FormalParameter{nodeNameParam, EnvKeyParam}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nodeName, err := args.Get(nodeNameParam)
		if err != nil {
			return nil, err
		}
		key, err := args.Get(EnvKeyParam)
		if err != nil {
			return nil, err
		}
		n, err := p.Query().Graph().GetNodeByName(nodeName.(string))
		if err != nil {
			return nil, err
		}
		_, ok := n.GetProperties()[key.(string)]
		return ok, nil
	})
	return op
}

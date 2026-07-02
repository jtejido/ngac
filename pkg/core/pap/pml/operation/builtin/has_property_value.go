package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var ValueParam = param.NewFormalParameter("value", typepkg.STRING_TYPE)

type HasPropertyValue struct {
	coreop.QueryOperation
}

func NewHasPropertyValue() *HasPropertyValue {
	op := &HasPropertyValue{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("has_property_value", typepkg.BOOLEAN_TYPE, []param.FormalParameter{nodeNameParam, EnvKeyParam, ValueParam}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nodeName, err := args.Get(nodeNameParam)
		if err != nil {
			return nil, err
		}
		key, err := args.Get(EnvKeyParam)
		if err != nil {
			return nil, err
		}
		value, err := args.Get(ValueParam)
		if err != nil {
			return nil, err
		}
		n, err := p.Query().Graph().GetNodeByName(nodeName.(string))
		if err != nil {
			return nil, err
		}
		properties := n.GetProperties()
		actual, ok := properties[key.(string)]
		return ok && actual == value.(string), nil
	})
	return op
}

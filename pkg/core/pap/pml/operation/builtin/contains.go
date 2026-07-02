package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var (
	ArrParam     = param.NewFormalParameter("arr", typepkg.ListOf(typepkg.ANY_TYPE))
	ElementParam = param.NewFormalParameter("element", typepkg.ANY_TYPE)
)

type Contains struct {
	coreop.Function
}

func NewContains() *Contains {
	op := &Contains{Function: coreop.Function{Operation: coreop.NewOperation("contains", typepkg.BOOLEAN_TYPE, []param.FormalParameter{ArrParam, ElementParam}, nil)}}
	op.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		arr, err := args.Get(ArrParam)
		if err != nil {
			return nil, err
		}
		element, err := args.Get(ElementParam)
		if err != nil {
			return nil, err
		}
		for _, item := range arr.([]any) {
			if item == element {
				return true, nil
			}
		}
		return false, nil
	})
	return op
}

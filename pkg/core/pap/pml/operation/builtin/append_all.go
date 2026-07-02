package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var SrcListParam = param.NewFormalParameter("src", typepkg.ListOf(typepkg.ANY_TYPE))

type AppendAll struct {
	coreop.Function
}

func NewAppendAll() *AppendAll {
	op := &AppendAll{Function: coreop.Function{Operation: coreop.NewOperation("append_all", typepkg.ListOf(typepkg.ANY_TYPE), []param.FormalParameter{DstParam, SrcListParam}, nil)}}
	op.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		dst, err := args.Get(DstParam)
		if err != nil {
			return nil, err
		}
		src, err := args.Get(SrcListParam)
		if err != nil {
			return nil, err
		}
		list := dst.([]any)
		list = append(list, src.([]any)...)
		return list, nil
	})
	return op
}

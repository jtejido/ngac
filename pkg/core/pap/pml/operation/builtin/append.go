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
	DstParam = param.NewFormalParameter("dst", typepkg.ListOf(typepkg.ANY_TYPE))
	SrcParam = param.NewFormalParameter("src", typepkg.ANY_TYPE)
)

type Append struct {
	coreop.Function
}

func NewAppend() *Append {
	op := &Append{Function: coreop.Function{Operation: coreop.NewOperation("append", typepkg.ListOf(typepkg.ANY_TYPE), []param.FormalParameter{DstParam, SrcParam}, nil)}}
	op.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		dst, err := args.Get(DstParam)
		if err != nil {
			return nil, err
		}
		src, err := args.Get(SrcParam)
		if err != nil {
			return nil, err
		}
		list := dst.([]any)
		list = append(list, src)
		return list, nil
	})
	return op
}

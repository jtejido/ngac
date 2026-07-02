package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var ObjParam = param.NewFormalParameter("obj", typepkg.ANY_TYPE)

type IsNull struct {
	coreop.Function
}

func NewIsNull() *IsNull {
	op := &IsNull{Function: coreop.Function{Operation: coreop.NewOperation("is_null", typepkg.BOOLEAN_TYPE, []param.FormalParameter{ObjParam}, nil)}}
	op.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		value, err := args.Get(ObjParam)
		if err != nil {
			return nil, err
		}
		return value == nil, nil
	})
	return op
}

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
	MapParam = param.NewFormalParameter("map", typepkg.MapOf(typepkg.ANY_TYPE, typepkg.ANY_TYPE))
	KeyParam = param.NewFormalParameter("key", typepkg.ANY_TYPE)
)

type ContainsKey struct {
	coreop.Function
}

func NewContainsKey() *ContainsKey {
	op := &ContainsKey{Function: coreop.Function{Operation: coreop.NewOperation("contains_key", typepkg.BOOLEAN_TYPE, []param.FormalParameter{MapParam, KeyParam}, nil)}}
	op.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		m, err := args.Get(MapParam)
		if err != nil {
			return nil, err
		}
		key, err := args.Get(KeyParam)
		if err != nil {
			return nil, err
		}
		_, ok := m.(map[any]any)[key]
		return ok, nil
	})
	return op
}

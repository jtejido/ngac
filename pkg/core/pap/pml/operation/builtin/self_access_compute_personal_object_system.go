package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type SelfAccessComputePersonalObjectSystem struct {
	operation.QueryOperation
}

func NewSelfAccessComputePersonalObjectSystem() *SelfAccessComputePersonalObjectSystem {
	op := &SelfAccessComputePersonalObjectSystem{
		QueryOperation: operation.QueryOperation{Operation: operation.NewOperation("self_compute_personal_object_system", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ListOf(typepkg.STRING_TYPE)), nil, nil)},
	}
	op.WithExecutor(func(p modification.PolicyMachine, userCtx policyctx.UserContext, _ arg.Args) (any, error) {
		values, err := p.Query().Access().ComputePersonalObjectSystem(userCtx)
		if err != nil {
			return nil, err
		}
		return nodePrivilegeValueMap(values), nil
	})
	return op
}

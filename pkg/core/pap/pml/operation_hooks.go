package pml

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func init() {
	pmloperation.NewRequiredCapabilityRuntimeHook = func(userCtx policyctx.UserContext, papInstance pap.Runtime) (pmloperation.RequiredCapabilityRuntime, error) {
		execCtx, err := pmlcontext.NewExecutionContext(userCtx, papInstance)
		if err != nil {
			return pmloperation.RequiredCapabilityRuntime{}, err
		}
		return pmloperation.RequiredCapabilityRuntime{
			Ctx: execCtx,
			SetVariable: func(name string, value any) {
				execCtx.Scope().UpdateVariable(name, value)
			},
		}, nil
	}
}

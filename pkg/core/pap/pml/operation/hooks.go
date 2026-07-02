package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type RequiredCapabilityRuntime struct {
	Ctx         any
	SetVariable func(name string, value any)
}

var NewRequiredCapabilityRuntimeHook func(policyctx.UserContext, pap.Runtime) (RequiredCapabilityRuntime, error)

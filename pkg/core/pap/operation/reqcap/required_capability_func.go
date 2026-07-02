package reqcap

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type RequiredCapabilityFunc func(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (bool, error)

func (f RequiredCapabilityFunc) GetRequiredPrivileges() []RequiredPrivilege {
	return []RequiredPrivilege{}
}

func (f RequiredCapabilityFunc) IsSatisfied(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (bool, error) {
	return f(p, userCtx, args)
}

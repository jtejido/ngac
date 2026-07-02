package reqcap

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type RequiredCapability interface {
	GetRequiredPrivileges() []RequiredPrivilege
	IsSatisfied(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (bool, error)
}

type requiredCapability struct {
	requiredPrivileges []RequiredPrivilege
}

func NewRequiredCapability(requiredPrivileges ...RequiredPrivilege) RequiredCapability {
	return requiredCapability{requiredPrivileges: append([]RequiredPrivilege{}, requiredPrivileges...)}
}

func (r requiredCapability) GetRequiredPrivileges() []RequiredPrivilege {
	return append([]RequiredPrivilege{}, r.requiredPrivileges...)
}

func (r requiredCapability) IsSatisfied(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (bool, error) {
	if len(r.requiredPrivileges) == 0 {
		return true, nil
	}
	for _, rp := range r.requiredPrivileges {
		ok, err := rp.IsSatisfied(p, userCtx, args)
		if err != nil || !ok {
			return false, err
		}
	}
	return true, nil
}

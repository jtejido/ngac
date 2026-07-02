package reqcap

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type RequiredPrivilege interface {
	IsSatisfied(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (bool, error)
	GetRequired() accessright.AccessRightSet
}

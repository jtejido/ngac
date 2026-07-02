package graph

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var (
	DeassignAscendantParam   = param.NewNodeIDFormalParameter("ascendant").FormalParameter
	DeassignDescendantsParam = param.NewNodeIDListFormalParameter("descendants").FormalParameter
)

func init() {
	operation.RegisterAdminOperation(NewDeassignOp())
}

func NewDeassignOp() operation.AdminOperation {
	req := reqcap.NewRequiredCapability(
		reqcap.NewRequiredPrivilegeOnParameter(DeassignAscendantParam, accessright.NewAdmin(accessright.AdminGraphAssignmentAscendantDelete)),
		reqcap.NewRequiredPrivilegeOnParameter(DeassignDescendantsParam, accessright.NewAdmin(accessright.AdminGraphAssignmentDescendantDelete)),
	)
	op := operation.NewAdminOperation("deassign", typepkg.VOID_TYPE, []param.FormalParameter{DeassignAscendantParam, DeassignDescendantsParam}, []reqcap.RequiredCapability{req})
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		ascVal, err := args.Get(DeassignAscendantParam)
		if err != nil {
			return nil, err
		}
		descVal, err := args.Get(DeassignDescendantsParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Graph().Deassign(ascVal.(int64), toInt64Slice(descVal))
	})
	return op
}

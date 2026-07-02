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
	AssignAscendantParam   = param.NewNodeIDFormalParameter("ascendant").FormalParameter
	AssignDescendantsParam = param.NewNodeIDListFormalParameter("descendants").FormalParameter
)

func init() {
	operation.RegisterAdminOperation(NewAssignOp())
}

func NewAssignOp() operation.AdminOperation {
	req := reqcap.NewRequiredCapability(
		reqcap.NewRequiredPrivilegeOnParameter(AssignAscendantParam, accessright.NewAdmin(accessright.AdminGraphAssignmentAscendantCreate)),
		reqcap.NewRequiredPrivilegeOnParameter(AssignDescendantsParam, accessright.NewAdmin(accessright.AdminGraphAssignmentDescendantCreate)),
	)
	op := operation.NewAdminOperation("assign", typepkg.VOID_TYPE, []param.FormalParameter{AssignAscendantParam, AssignDescendantsParam}, []reqcap.RequiredCapability{req})
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		ascVal, err := args.Get(AssignAscendantParam)
		if err != nil {
			return nil, err
		}
		descVal, err := args.Get(AssignDescendantsParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Graph().Assign(ascVal.(int64), toInt64Slice(descVal))
	})
	return op
}

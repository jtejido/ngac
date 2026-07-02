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
	DissociateUAParam     = param.NewNodeIDFormalParameter("ua").FormalParameter
	DissociateTargetParam = param.NewNodeIDFormalParameter("target").FormalParameter
)

func init() {
	operation.RegisterAdminOperation(NewDissociateOp())
}

func NewDissociateOp() operation.AdminOperation {
	req := reqcap.NewRequiredCapability(
		reqcap.NewRequiredPrivilegeOnParameter(DissociateUAParam, accessright.NewAdmin(accessright.AdminGraphAssociationUADelete)),
		reqcap.NewRequiredPrivilegeOnParameter(DissociateTargetParam, accessright.NewAdmin(accessright.AdminGraphAssociationTargetDelete)),
	)
	op := operation.NewAdminOperation("dissociate", typepkg.VOID_TYPE, []param.FormalParameter{DissociateUAParam, DissociateTargetParam}, []reqcap.RequiredCapability{req})
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		uaVal, err := args.Get(DissociateUAParam)
		if err != nil {
			return nil, err
		}
		targetVal, err := args.Get(DissociateTargetParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Graph().Dissociate(uaVal.(int64), targetVal.(int64))
	})
	return op
}

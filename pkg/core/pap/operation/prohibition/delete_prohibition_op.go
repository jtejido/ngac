package prohibition

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func init() {
	operation.RegisterAdminOperation(NewDeleteProhibitionOp())
}

func NewDeleteProhibitionOp() ProhibitionOp {
	req := reqcap.NewRequiredCapability(
		reqcap.NewRequiredPrivilegeOnParameter(NodeIDParam, accessright.NewAdmin(accessright.AdminProhibitionNodeDelete)),
		reqcap.NewRequiredPrivilegeOnParameter(InclusionSetParam, accessright.NewAdmin(accessright.AdminProhibitionInclusionDelete)),
		reqcap.NewRequiredPrivilegeOnParameter(ExclusionSetParam, accessright.NewAdmin(accessright.AdminProhibitionExclusionDelete)),
	)
	op := newProhibitionOp("delete_prohibition", []param.FormalParameter{operation.NameParam, NodeIDParam, InclusionSetParam, ExclusionSetParam}, req)
	op.AdminOperation.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nameVal, err := args.Get(operation.NameParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Prohibitions().DeleteProhibition(nameVal.(string))
	})
	return op
}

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

var DeleteNodeIDParam = param.NewNodeIDFormalParameter("id").FormalParameter

func init() {
	operation.RegisterAdminOperation(NewDeleteNodeOp())
}

func NewDeleteNodeOp() operation.AdminOperation {
	req := reqcap.NewRequiredCapability(reqcap.NewRequiredPrivilegeOnParameter(DeleteNodeIDParam, accessright.NewAdmin(accessright.AdminGraphNodeDelete)))
	op := operation.NewAdminOperation("delete_node", typepkg.VOID_TYPE, []param.FormalParameter{DeleteNodeIDParam}, []reqcap.RequiredCapability{req})
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		idVal, err := args.Get(DeleteNodeIDParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Graph().DeleteNode(idVal.(int64))
	})
	return op
}

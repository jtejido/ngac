package operationops

import (
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func init() {
	operation.RegisterAdminOperation(NewDeleteOperationOp())
}

func NewDeleteOperationOp() operation.AdminOperation {
	req := reqcap.NewRequiredCapability(reqcap.NewRequiredPrivilegeOnNode(admin.PMAdminOperations.NodeName(), accessright.NewAdmin(accessright.AdminOperationDelete)))
	op := operation.NewAdminOperation("delete_operation", typepkg.VOID_TYPE, []param.FormalParameter{operation.NameParam}, []reqcap.RequiredCapability{req})
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nameVal, err := args.Get(operation.NameParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Operations().DeleteOperation(nameVal.(string))
	})
	return op
}

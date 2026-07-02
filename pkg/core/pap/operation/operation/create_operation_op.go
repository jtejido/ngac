package operationops

import (
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var OperationParam = param.NewFormalParameter("operation", typepkg.AdminOperationType{})

func init() {
	operation.RegisterAdminOperation(NewCreateOperationOp())
}

func NewCreateOperationOp() operation.AdminOperation {
	op := operation.NewAdminOperationOnNode("create_operation", typepkg.VOID_TYPE, []param.FormalParameter{OperationParam}, admin.PMAdminOperations, accessright.AdminOperationCreate)
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		opVal, err := args.Get(OperationParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Operations().CreateOperation(opVal)
	})
	return op
}

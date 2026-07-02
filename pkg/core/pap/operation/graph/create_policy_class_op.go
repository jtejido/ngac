package graph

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

func init() {
	operation.RegisterAdminOperation(NewCreatePolicyClassOp())
}

func NewCreatePolicyClassOp() operation.AdminOperation {
	op := operation.NewAdminOperationOnNode("create_policy_class", typepkg.LONG_TYPE, []param.FormalParameter{operation.NameParam}, admin.PMAdminPolicyClasses, accessright.AdminGraphNodeCreate)
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nameVal, err := args.Get(operation.NameParam)
		if err != nil {
			return nil, err
		}
		return p.Modify().Graph().CreatePolicyClass(nameVal.(string))
	})
	return op
}

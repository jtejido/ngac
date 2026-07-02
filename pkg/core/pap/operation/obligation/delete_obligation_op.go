package obligation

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
	operation.RegisterAdminOperation(NewDeleteObligationOp())
}

func NewDeleteObligationOp() operation.AdminOperation {
	op := operation.NewAdminOperationOnNode("delete_obligation", typepkg.VOID_TYPE, []param.FormalParameter{operation.NameParam}, admin.PMAdminObligations, accessright.AdminObligationDelete)
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nameVal, err := args.Get(operation.NameParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Obligations().DeleteObligation(nameVal.(string))
	})
	return op
}

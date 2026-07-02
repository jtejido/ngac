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

func init() {
	operation.RegisterAdminOperation(NewSetResourceAccessRightsOp())
}

func NewSetResourceAccessRightsOp() operation.AdminOperation {
	op := operation.NewAdminOperationOnNode("set_resource_access_rights", typepkg.VOID_TYPE, []param.FormalParameter{operation.ARSetParam}, admin.PMAdminOperations, accessright.AdminPolicyResourceAccessRightsUpdate)
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		arsetVal, err := args.Get(operation.ARSetParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Operations().SetResourceAccessRights(accessright.New(toStringSlice(arsetVal)...))
	})
	return op
}

func toStringSlice(v any) []string {
	switch s := v.(type) {
	case []string:
		return append([]string{}, s...)
	case []any:
		out := make([]string, 0, len(s))
		for _, item := range s {
			if str, ok := item.(string); ok {
				out = append(out, str)
			}
		}
		return out
	default:
		return nil
	}
}

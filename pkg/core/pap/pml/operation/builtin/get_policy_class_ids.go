package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type GetPolicyClassIDs struct {
	operation.QueryOperation
}

func NewGetPolicyClassIds() *GetPolicyClassIDs {
	op := &GetPolicyClassIDs{
		QueryOperation: operation.QueryOperation{Operation: operation.NewOperation("get_policy_class_ids", typepkg.ListOf(typepkg.LONG_TYPE), nil, nil)},
	}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		ids, err := p.Query().Graph().GetPolicyClasses()
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, len(ids))
		for _, id := range ids {
			out = append(out, id)
		}
		return out, nil
	})
	return op
}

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
	operation.RegisterAdminOperation(NewCreateNodeProhibitionOp())
}

func NewCreateNodeProhibitionOp() ProhibitionOp {
	req := reqcap.NewRequiredCapability(
		reqcap.NewRequiredPrivilegeOnParameter(NodeIDParam, accessright.NewAdmin(accessright.AdminProhibitionNodeCreate)),
		reqcap.NewRequiredPrivilegeOnParameter(InclusionSetParam, accessright.NewAdmin(accessright.AdminProhibitionInclusionCreate)),
		reqcap.NewRequiredPrivilegeOnParameter(ExclusionSetParam, accessright.NewAdmin(accessright.AdminProhibitionExclusionCreate)),
	)
	op := newProhibitionOp("create_node_prohibition", []param.FormalParameter{operation.NameParam, NodeIDParam, operation.ARSetParam, InclusionSetParam, ExclusionSetParam, IsConjunctiveParam}, req)
	op.AdminOperation.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nameVal, err := args.Get(operation.NameParam)
		if err != nil {
			return nil, err
		}
		nodeVal, err := args.Get(NodeIDParam)
		if err != nil {
			return nil, err
		}
		arsetVal, err := args.Get(operation.ARSetParam)
		if err != nil {
			return nil, err
		}
		incVal, err := args.Get(InclusionSetParam)
		if err != nil {
			return nil, err
		}
		excVal, err := args.Get(ExclusionSetParam)
		if err != nil {
			return nil, err
		}
		conjVal, err := args.Get(IsConjunctiveParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Prohibitions().CreateNodeProhibition(nameVal.(string), nodeVal.(int64), accessright.New(toStringSlice(arsetVal)...), toIDSet(incVal), toIDSet(excVal), conjVal.(bool))
	})
	return op
}

func toIDSet(v any) map[int64]struct{} {
	out := map[int64]struct{}{}
	for _, id := range toInt64Slice(v) {
		out[id] = struct{}{}
	}
	return out
}

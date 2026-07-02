package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type SelfAccessComputeDeniedPrivileges struct {
	operation.QueryOperation
}

func NewSelfAccessComputeDeniedPrivileges() *SelfAccessComputeDeniedPrivileges {
	op := &SelfAccessComputeDeniedPrivileges{
		QueryOperation: operation.QueryOperation{Operation: operation.NewOperation("self_compute_denied_privileges", typepkg.ListOf(typepkg.STRING_TYPE), []param.FormalParameter{SelfAccessNodeNameParam.FormalParameter}, nil)},
	}
	op.WithExecutor(func(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
		nodeName, err := args.Get(SelfAccessNodeNameParam.FormalParameter)
		if err != nil {
			return nil, err
		}
		nodeID, err := p.Query().Graph().GetNodeID(nodeName.(string))
		if err != nil {
			return nil, err
		}
		denied, err := p.Query().Access().ComputeDeniedPrivileges(userCtx, policyctx.TargetNodeByID(nodeID))
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, len(denied))
		for _, accessRight := range sortedAccessRightList(denied) {
			out = append(out, accessRight)
		}
		return out, nil
	})
	return op
}

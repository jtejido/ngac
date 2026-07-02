package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var NodeNamesParam = param.NewFormalParameter("node_names", typepkg.ListOf(typepkg.STRING_TYPE))

type SelfAccessComputePrivilegesBatch struct {
	operation.QueryOperation
}

func NewSelfAccessComputePrivilegesBatch() *SelfAccessComputePrivilegesBatch {
	op := &SelfAccessComputePrivilegesBatch{
		QueryOperation: operation.QueryOperation{Operation: operation.NewOperation("self_compute_privileges_batch", typepkg.ListOf(typepkg.ListOf(typepkg.STRING_TYPE)), []param.FormalParameter{NodeNamesParam}, nil)},
	}
	op.WithExecutor(func(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
		nodeNamesRaw, err := args.Get(NodeNamesParam)
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, len(nodeNamesRaw.([]any)))
		for _, nodeName := range stringSliceFromListValue(nodeNamesRaw) {
			nodeID, err := p.Query().Graph().GetNodeID(nodeName)
			if err != nil {
				return nil, err
			}
			privileges, err := p.Query().Access().ComputePrivileges(userCtx, policyctx.TargetNodeByID(nodeID))
			if err != nil {
				return nil, err
			}
			list := make([]any, 0, len(privileges))
			for _, accessRight := range sortedAccessRightList(privileges) {
				list = append(list, accessRight)
			}
			out = append(out, list)
		}
		return out, nil
	})
	return op
}

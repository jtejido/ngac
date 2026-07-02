package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type SelfAccessComputeSubgraphPrivileges struct {
	operation.QueryOperation
}

func NewSelfAccessComputeSubgraphPrivileges() *SelfAccessComputeSubgraphPrivileges {
	op := &SelfAccessComputeSubgraphPrivileges{
		QueryOperation: operation.QueryOperation{Operation: operation.NewOperation("self_compute_subgraph_privileges", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ListOf(typepkg.STRING_TYPE)), []param.FormalParameter{SelfAccessNodeNameParam.FormalParameter}, nil)},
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
		subgraphPrivileges, err := p.Query().Access().ComputeSubgraphPrivileges(userCtx, nodeID)
		if err != nil {
			return nil, err
		}
		out := map[string][]string{}
		flattenSubgraphPrivilegeValues(subgraphPrivileges, out)
		return out, nil
	})
	return op
}

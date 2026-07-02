package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var SelfAccessNodeNameParam = param.NewNodeNameFormalParameter("node_name")

type SelfAccessComputeAdjacentAscendantPrivileges struct {
	operation.QueryOperation
}

func NewSelfAccessComputeAdjacentAscendantPrivileges() *SelfAccessComputeAdjacentAscendantPrivileges {
	op := &SelfAccessComputeAdjacentAscendantPrivileges{
		QueryOperation: operation.QueryOperation{Operation: operation.NewOperation("self_compute_adjacent_ascendant_privileges", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ListOf(typepkg.STRING_TYPE)), []param.FormalParameter{SelfAccessNodeNameParam.FormalParameter}, nil)},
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
		values, err := p.Query().Access().ComputeAdjacentAscendantPrivileges(userCtx, nodeID)
		if err != nil {
			return nil, err
		}
		return nodePrivilegeValueMap(values), nil
	})
	return op
}

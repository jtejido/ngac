package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type GetAdjacentDescendants struct {
	coreop.QueryOperation
}

func NewGetAdjacentDescendants() *GetAdjacentDescendants {
	op := &GetAdjacentDescendants{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("get_adjacent_descendants", typepkg.ListOf(typepkg.STRING_TYPE), []param.FormalParameter{nodeNameParam}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nodeName, err := args.Get(nodeNameParam)
		if err != nil {
			return nil, err
		}
		nodeID, err := p.Query().Graph().GetNodeID(nodeName.(string))
		if err != nil {
			return nil, err
		}
		ids, err := p.Query().Graph().GetAdjacentDescendants(nodeID)
		if err != nil {
			return nil, err
		}
		return nameListForNodeIDs(p.Query().Graph(), ids)
	})
	return op
}

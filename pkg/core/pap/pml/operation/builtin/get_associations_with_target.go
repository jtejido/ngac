package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type GetAssociationsWithTarget struct {
	coreop.QueryOperation
}

func NewGetAssociationsWithTarget() *GetAssociationsWithTarget {
	op := &GetAssociationsWithTarget{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("get_associations_with_target", typepkg.ListOf(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE)), []param.FormalParameter{nodeNameParam}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		target, err := args.Get(nodeNameParam)
		if err != nil {
			return nil, err
		}
		nodeID, err := p.Query().Graph().GetNodeID(target.(string))
		if err != nil {
			return nil, err
		}
		associations, err := p.Query().Graph().GetAssociationsWithTarget(nodeID)
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, len(associations))
		for _, association := range associations {
			value, err := associationValueMap(p.Query().Graph(), association)
			if err != nil {
				return nil, err
			}
			out = append(out, value)
		}
		return out, nil
	})
	return op
}

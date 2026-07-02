package builtin

import (
	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var (
	SearchTypeParam       = param.NewFormalParameter("type", typepkg.STRING_TYPE)
	SearchPropertiesParam = param.NewFormalParameter("properties", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE))
)

type Search struct {
	coreop.QueryOperation
}

func NewSearch() *Search {
	op := &Search{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("search", typepkg.ListOf(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE)), []param.FormalParameter{SearchTypeParam, SearchPropertiesParam}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nodeTypeRaw, err := args.Get(SearchTypeParam)
		if err != nil {
			return nil, err
		}
		propertiesRaw, err := args.Get(SearchPropertiesParam)
		if err != nil {
			return nil, err
		}
		nodeType, err := commonnode.ToNodeType(nodeTypeRaw.(string))
		if err != nil {
			return nil, err
		}
		nodes, err := p.Query().Graph().Search(nodeType, stringMapFromMapValue(propertiesRaw))
		if err != nil {
			return nil, err
		}
		out := make([]any, 0, len(nodes))
		for _, n := range nodes {
			out = append(out, nodeValueMap(n))
		}
		return out, nil
	})
	return op
}

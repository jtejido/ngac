package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type GetNodeType struct {
	coreop.QueryOperation
}

func NewGetNodeType() *GetNodeType {
	op := &GetNodeType{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("get_node_type", typepkg.STRING_TYPE, []param.FormalParameter{nodeNameParam}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nodeName, err := args.Get(nodeNameParam)
		if err != nil {
			return nil, err
		}
		n, err := p.Query().Graph().GetNodeByName(nodeName.(string))
		if err != nil {
			return nil, err
		}
		return n.GetType().String(), nil
	})
	return op
}

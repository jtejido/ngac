package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var NodeIDParam = param.NewNodeIDFormalParameter("id")

type Name struct {
	coreop.QueryOperation
}

func NewName() *Name {
	op := &Name{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("name", typepkg.STRING_TYPE, []param.FormalParameter{NodeIDParam.FormalParameter}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nodeID, err := args.Get(NodeIDParam.FormalParameter)
		if err != nil {
			return nil, err
		}
		n, err := p.Query().Graph().GetNodeByID(nodeID.(int64))
		if err != nil {
			return nil, err
		}
		return n.GetName(), nil
	})
	return op
}

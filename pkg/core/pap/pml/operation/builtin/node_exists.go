package builtin

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type NodeExists struct {
	coreop.QueryOperation
}

func NewNodeExists() *NodeExists {
	op := &NodeExists{QueryOperation: coreop.QueryOperation{Operation: coreop.NewOperation("node_exists", typepkg.BOOLEAN_TYPE, []param.FormalParameter{nodeNameParam}, nil)}}
	op.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nodeName, err := args.Get(nodeNameParam)
		if err != nil {
			return nil, err
		}
		return p.Query().Graph().NodeExistsByName(nodeName.(string))
	})
	return op
}

package graph

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var CreateNodeDescendantsParam = param.NewNodeIDListFormalParameter("descendants").FormalParameter

type CreateNodeOp struct {
	operation.AdminOperation
	createNode func(modification.PolicyMachine, string, []int64) (int64, error)
}

func newCreateNodeOp(name string, createNode func(modification.PolicyMachine, string, []int64) (int64, error)) CreateNodeOp {
	req := reqcap.NewRequiredCapability(reqcap.NewRequiredPrivilegeOnParameter(CreateNodeDescendantsParam, accessright.NewAdmin(accessright.AdminGraphNodeCreate)))
	base := operation.NewAdminOperation(name, typepkg.LONG_TYPE, []param.FormalParameter{operation.NameParam, CreateNodeDescendantsParam}, []reqcap.RequiredCapability{req})
	op := CreateNodeOp{AdminOperation: base, createNode: createNode}
	op.AdminOperation.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nameVal, err := args.Get(operation.NameParam)
		if err != nil {
			return nil, err
		}
		descVal, err := args.Get(CreateNodeDescendantsParam)
		if err != nil {
			return nil, err
		}
		return op.createNode(p, nameVal.(string), toInt64Slice(descVal))
	})
	return op
}

func toInt64Slice(v any) []int64 {
	switch s := v.(type) {
	case []int64:
		return append([]int64{}, s...)
	case []any:
		out := make([]int64, 0, len(s))
		for _, item := range s {
			if id, ok := item.(int64); ok {
				out = append(out, id)
			}
		}
		return out
	default:
		return nil
	}
}

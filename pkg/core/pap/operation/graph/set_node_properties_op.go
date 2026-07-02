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

var SetNodePropsNodeIDParam = param.NewNodeIDFormalParameter("id").FormalParameter

func init() {
	operation.RegisterAdminOperation(NewSetNodePropertiesOp())
}

func NewSetNodePropertiesOp() operation.AdminOperation {
	req := reqcap.NewRequiredCapability(reqcap.NewRequiredPrivilegeOnParameter(SetNodePropsNodeIDParam, accessright.NewAdmin(accessright.AdminGraphNodeUpdate)))
	op := operation.NewAdminOperation("set_node_properties", typepkg.VOID_TYPE, []param.FormalParameter{SetNodePropsNodeIDParam, operation.PropertiesParam}, []reqcap.RequiredCapability{req})
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		idVal, err := args.Get(SetNodePropsNodeIDParam)
		if err != nil {
			return nil, err
		}
		propsVal, err := args.Get(operation.PropertiesParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Graph().SetNodeProperties(idVal.(int64), toStringMap(propsVal))
	})
	return op
}

func toStringMap(v any) map[string]string {
	switch m := v.(type) {
	case map[string]string:
		out := make(map[string]string, len(m))
		for k, val := range m {
			out[k] = val
		}
		return out
	case map[any]any:
		out := make(map[string]string, len(m))
		for k, val := range m {
			ks, _ := k.(string)
			vs, _ := val.(string)
			out[ks] = vs
		}
		return out
	default:
		return nil
	}
}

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

var (
	AssociateUAParam     = param.NewNodeIDFormalParameter("ua").FormalParameter
	AssociateTargetParam = param.NewNodeIDFormalParameter("target").FormalParameter
)

func init() {
	operation.RegisterAdminOperation(NewAssociateOp())
}

func NewAssociateOp() operation.AdminOperation {
	req := reqcap.NewRequiredCapability(
		reqcap.NewRequiredPrivilegeOnParameter(AssociateUAParam, accessright.NewAdmin(accessright.AdminGraphAssociationUACreate)),
		reqcap.NewRequiredPrivilegeOnParameter(AssociateTargetParam, accessright.NewAdmin(accessright.AdminGraphAssociationTargetCreate)),
	)
	op := operation.NewAdminOperation("associate", typepkg.VOID_TYPE, []param.FormalParameter{AssociateUAParam, AssociateTargetParam, operation.ARSetParam}, []reqcap.RequiredCapability{req})
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		uaVal, err := args.Get(AssociateUAParam)
		if err != nil {
			return nil, err
		}
		targetVal, err := args.Get(AssociateTargetParam)
		if err != nil {
			return nil, err
		}
		arsetVal, err := args.Get(operation.ARSetParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Graph().Associate(uaVal.(int64), targetVal.(int64), accessright.New(toStringSlice(arsetVal)...))
	})
	return op
}

func toStringSlice(v any) []string {
	switch s := v.(type) {
	case []string:
		return append([]string{}, s...)
	case []any:
		out := make([]string, 0, len(s))
		for _, item := range s {
			if str, ok := item.(string); ok {
				out = append(out, str)
			}
		}
		return out
	default:
		return nil
	}
}

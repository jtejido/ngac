package operation

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	papquery "github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type ResourceOperation struct {
	Operation
	executeQueryFunc func(papquery.PolicyQuery, policyctx.UserContext, arg.Args) (any, error)
}

func (ResourceOperation) IsResourceOperation() bool { return true }

func (o *ResourceOperation) WithExecutor(fn func(papquery.PolicyQuery, policyctx.UserContext, arg.Args) (any, error)) *ResourceOperation {
	o.executeQueryFunc = fn
	return o
}

func (o *ResourceOperation) WithVoidExecutor(fn func(papquery.PolicyQuery, policyctx.UserContext, arg.Args) error) *ResourceOperation {
	o.executeQueryFunc = func(query papquery.PolicyQuery, userCtx policyctx.UserContext, args arg.Args) (any, error) {
		if err := fn(query, userCtx, args); err != nil {
			return nil, err
		}
		return nil, nil
	}
	return o
}

func (o ResourceOperation) Execute(p modification.PAP, userCtx policyctx.UserContext, args arg.Args) (any, error) {
	if o.executeQueryFunc != nil {
		if p == nil || p.Query() == nil {
			return nil, fmt.Errorf("resource operation %s requires a policy query", o.GetName())
		}
		return o.executeQueryFunc(p.Query(), userCtx, args)
	}
	return o.Operation.Execute(p, userCtx, args)
}

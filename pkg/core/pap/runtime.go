package pap

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type Runtime interface {
	modification.PolicyMachine
	Query() query.PolicyQuery
	Modify() modification.PolicyModification
	ExecuteOperation(op operation.Op, userCtx policyctx.UserContext, args arg.Args) (any, error)
}

package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type OperationExecutor interface {
	ExecuteOperation(operation Op, userCtx policyctx.UserContext, args arg.Args) (any, error)
}

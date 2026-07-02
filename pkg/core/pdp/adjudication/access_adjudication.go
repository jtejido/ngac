package adjudication

import policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"

type AccessAdjudication interface {
	AdjudicateOperation(user policyctx.UserContext, operation string, args map[string]any) (any, error)
	AdjudicateRoutine(user policyctx.UserContext, operationRequests []OperationRequest) error
}

package query

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp/adjudication"
)

type OperationsQueryAdjudicator struct {
	adjudication.Adjudicator
}

func NewOperationsQueryAdjudicator(pap adjudication.PolicyQueryProvider, userCtx policyctx.UserContext) OperationsQueryAdjudicator {
	return OperationsQueryAdjudicator{Adjudicator: adjudication.NewAdjudicator(pap, userCtx)}
}

func (o OperationsQueryAdjudicator) GetResourceAccessRights() (accessright.AccessRightSet, error) {
	return o.PolicyQuery().Operations().GetResourceAccessRights()
}

func (o OperationsQueryAdjudicator) GetOperations() ([]any, error) {
	return o.PolicyQuery().Operations().GetOperations()
}

func (o OperationsQueryAdjudicator) GetOperationNames() ([]string, error) {
	return o.PolicyQuery().Operations().GetOperationNames()
}

func (o OperationsQueryAdjudicator) GetOperation(name string) (any, error) {
	return o.PolicyQuery().Operations().GetOperation(name)
}

func (o OperationsQueryAdjudicator) OperationExists(name string) (bool, error) {
	return o.PolicyQuery().Operations().OperationExists(name)
}

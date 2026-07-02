package pdp

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

type UnauthorizedException = pdpunauth.UnauthorizedException

func UnauthorizedForOperation(graphQuery query.GraphQuery, userContext policyctx.UserContext, operation string) *UnauthorizedException {
	return pdpunauth.ForOperation(graphQuery, userContext, operation)
}

func UnauthorizedWithMessage(message string) *UnauthorizedException {
	return pdpunauth.WithMessage(message)
}

func UnauthorizedForTarget(graphQuery query.GraphQuery, userContext policyctx.UserContext, targetContext policyctx.TargetContext, has accessright.AccessRightSet, required []string) *UnauthorizedException {
	return pdpunauth.ForTarget(graphQuery, userContext, targetContext, has, required)
}

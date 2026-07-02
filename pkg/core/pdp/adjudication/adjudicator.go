package adjudication

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	papquery "github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

type PolicyQueryProvider interface {
	Query() papquery.PolicyQuery
}

type Adjudicator struct {
	pap     PolicyQueryProvider
	userCtx policyctx.UserContext
}

func NewAdjudicator(pap PolicyQueryProvider, userCtx policyctx.UserContext) Adjudicator {
	return Adjudicator{pap: pap, userCtx: userCtx}
}

func (a Adjudicator) PolicyQuery() papquery.PolicyQuery {
	return a.pap.Query()
}

func (a Adjudicator) UserContext() policyctx.UserContext {
	return a.userCtx
}

func (a Adjudicator) Check(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext, required ...accessright.AdminAccessRight) error {
	requiredSet := accessright.NewAdmin(required...)
	computed, err := a.pap.Query().Access().ComputePrivileges(userCtx, targetCtx)
	if err != nil {
		return err
	}
	if containsAllAndNonEmpty(computed, requiredSet) {
		return nil
	}
	return pdpunauth.ForTarget(a.pap.Query().Graph(), userCtx, targetCtx, computed, accessRightNames(requiredSet))
}

func containsAllAndNonEmpty(have, required accessright.AccessRightSet) bool {
	if have == nil || have.IsEmpty() {
		return false
	}
	for value := range required {
		if !have.Contains(value) {
			return false
		}
	}
	return true
}

func accessRightNames(required accessright.AccessRightSet) []string {
	out := make([]string, 0, len(required))
	for value := range required {
		out = append(out, value)
	}
	return out
}

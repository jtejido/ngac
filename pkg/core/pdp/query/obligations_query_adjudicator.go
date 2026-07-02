package query

import (
	"errors"

	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp/adjudication"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

type ObligationsQueryAdjudicator struct {
	adjudication.Adjudicator
}

func NewObligationsQueryAdjudicator(pap adjudication.PolicyQueryProvider, userCtx policyctx.UserContext) ObligationsQueryAdjudicator {
	return ObligationsQueryAdjudicator{Adjudicator: adjudication.NewAdjudicator(pap, userCtx)}
}

func (o ObligationsQueryAdjudicator) GetObligations() ([]obligation.Obligation, error) {
	obligations, err := o.PolicyQuery().Obligations().GetObligations()
	if err != nil {
		return nil, err
	}
	return o.filterObligations(obligations)
}

func (o ObligationsQueryAdjudicator) ObligationExists(name string) (bool, error) {
	exists, err := o.PolicyQuery().Obligations().ObligationExists(name)
	if err != nil || !exists {
		return exists, err
	}
	if _, err := o.GetObligation(name); err != nil {
		var unauthorized *pdpunauth.UnauthorizedException
		if errors.As(err, &unauthorized) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (o ObligationsQueryAdjudicator) GetObligation(name string) (*obligation.Obligation, error) {
	ob, err := o.PolicyQuery().Obligations().GetObligation(name)
	if err != nil {
		return nil, err
	}
	if err := o.Check(o.UserContext(), o.authorTarget(ob.Author()), accessright.AdminObligationList); err != nil {
		return nil, err
	}
	return ob, nil
}

func (o ObligationsQueryAdjudicator) GetObligationsWithAuthor(authorCtx policyctx.NodeUserContext) ([]obligation.Obligation, error) {
	if err := o.Check(o.UserContext(), o.authorTarget(authorCtx), accessright.AdminObligationList); err != nil {
		return nil, err
	}
	obligations, err := o.PolicyQuery().Obligations().GetObligationsWithAuthor(authorCtx)
	if err != nil {
		return nil, err
	}
	return o.filterObligations(obligations)
}

func (o ObligationsQueryAdjudicator) authorTarget(author policyctx.NodeUserContext) policyctx.TargetContext {
	ids, err := author.ResolveNodeIDs(o.PolicyQuery().Graph())
	if err != nil || len(ids) == 0 {
		return policyctx.TargetNodeByID(0)
	}
	return policyctx.TargetNodeByID(ids[0])
}

func (o ObligationsQueryAdjudicator) filterObligations(obligations []obligation.Obligation) ([]obligation.Obligation, error) {
	filtered := make([]obligation.Obligation, 0, len(obligations))
	for _, ob := range obligations {
		if err := o.Check(o.UserContext(), o.authorTarget(ob.Author()), accessright.AdminObligationList); err != nil {
			var unauthorized *pdpunauth.UnauthorizedException
			if errors.As(err, &unauthorized) {
				continue
			}
			return nil, err
		}
		filtered = append(filtered, ob)
	}
	return filtered, nil
}

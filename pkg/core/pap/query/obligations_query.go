package query

import (
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type ObligationsQuery interface {
	GetObligations() ([]obligation.Obligation, error)
	ObligationExists(name string) (bool, error)
	GetObligation(name string) (*obligation.Obligation, error)
	GetObligationsWithAuthor(authorCtx policyctx.NodeUserContext) ([]obligation.Obligation, error)
}

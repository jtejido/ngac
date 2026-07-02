package store

import (
	"github.com/jtejido/ngac/pkg/core/common/tx"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type ObligationsStore interface {
	tx.Transactional

	CreateObligation(author policyctx.NodeUserContext, name string, eventPattern event.EventPattern, obligationResponse response.ObligationResponse) error
	DeleteObligation(name string) error
	GetObligations() ([]obligation.Obligation, error)
	ObligationExists(name string) (bool, error)
	GetObligation(name string) (*obligation.Obligation, error)
	GetObligationsWithAuthor(authorCtx policyctx.NodeUserContext) ([]obligation.Obligation, error)
}

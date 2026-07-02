package modification

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type ObligationsModifier struct {
	Modifier
}

func NewObligationsModifier(policyStore store.PolicyStore) *ObligationsModifier {
	return &ObligationsModifier{Modifier: NewModifier(policyStore)}
}

func (m *ObligationsModifier) CreateObligation(author policyctx.NodeUserContext, name string, eventPattern event.EventPattern, obligationResponse response.ObligationResponse) error {
	if err := m.checkCreateInput(author, name); err != nil {
		return err
	}
	return m.policyStore.Obligations().CreateObligation(author, name, eventPattern, obligationResponse)
}

func (m *ObligationsModifier) DeleteObligation(name string) error {
	proceed, err := m.checkDeleteInput(name)
	if err != nil || !proceed {
		return err
	}
	return m.policyStore.Obligations().DeleteObligation(name)
}

func (m *ObligationsModifier) checkCreateInput(author policyctx.NodeUserContext, name string) error {
	exists, err := m.policyStore.Graph().NodeExistsByID(author.ID)
	if err != nil {
		return err
	}
	if !exists {
		return exception.NewNodeDoesNotExistExceptionByID(author.ID)
	}

	exists, err = m.policyStore.Obligations().ObligationExists(name)
	if err != nil {
		return err
	}
	if exists {
		return exception.NewObligationNameExistsException(name)
	}
	return nil
}

func (m *ObligationsModifier) checkDeleteInput(name string) (bool, error) {
	return m.policyStore.Obligations().ObligationExists(name)
}

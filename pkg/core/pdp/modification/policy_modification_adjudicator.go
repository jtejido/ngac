package modification

import (
	papmod "github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/query"
)

type PolicyModificationAdjudicator struct {
	graph        GraphModificationAdjudicator
	prohibitions ProhibitionsModificationAdjudicator
	obligations  ObligationsModificationAdjudicator
	operations   OperationsModificationAdjudicator
}

func NewPolicyModificationAdjudicator(executor OperationExecutor, graphQuery query.GraphQuery, prohibitionsQuery query.ProhibitionsQuery) papmod.PolicyModification {
	return PolicyModificationAdjudicator{
		graph:        NewGraphModificationAdjudicator(executor),
		prohibitions: NewProhibitionsModificationAdjudicator(executor, prohibitionsQuery),
		obligations:  NewObligationsModificationAdjudicator(executor, graphQuery),
		operations:   NewOperationsModificationAdjudicator(executor),
	}
}

func (p PolicyModificationAdjudicator) Graph() papmod.GraphModification {
	return p.graph
}

func (p PolicyModificationAdjudicator) Prohibitions() papmod.ProhibitionsModification {
	return p.prohibitions
}

func (p PolicyModificationAdjudicator) Obligations() papmod.ObligationsModification {
	return p.obligations
}

func (p PolicyModificationAdjudicator) Operations() papmod.OperationsModification {
	return p.operations
}

package modification

import "github.com/jtejido/ngac/pkg/core/pap/id"

type PolicyModifier struct {
	graphModifier        *GraphModifier
	prohibitionsModifier *ProhibitionsModifier
	obligationsModifier  *ObligationsModifier
	operationsModifier   *OperationsModifier
}

func NewPolicyModifier(graphModifier *GraphModifier, prohibitionsModifier *ProhibitionsModifier, obligationsModifier *ObligationsModifier, operationsModifier *OperationsModifier) *PolicyModifier {
	return &PolicyModifier{
		graphModifier:        graphModifier,
		prohibitionsModifier: prohibitionsModifier,
		obligationsModifier:  obligationsModifier,
		operationsModifier:   operationsModifier,
	}
}

func (m *PolicyModifier) SetIDGenerator(idGenerator id.IDGenerator) {
	m.graphModifier.SetIDGenerator(idGenerator)
}

func (m PolicyModifier) Graph() GraphModification {
	return m.graphModifier
}

func (m PolicyModifier) Prohibitions() ProhibitionsModification {
	return m.prohibitionsModifier
}

func (m PolicyModifier) Obligations() ObligationsModification {
	return m.obligationsModifier
}

func (m PolicyModifier) Operations() OperationsModification {
	return m.operationsModifier
}

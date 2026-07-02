package exception

type ObligationRuleNameExistsException struct{ *PMException }

func NewObligationRuleNameExistsException(obligationName, ruleName string) *ObligationRuleNameExistsException {
	return &ObligationRuleNameExistsException{PMException: NewPMException("A rule with the name " + ruleName + " already exists in the obligation " + obligationName)}
}

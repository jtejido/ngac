package query

type PolicyQuerier struct {
	graphQuerier        GraphQuery
	prohibitionsQuerier ProhibitionsQuery
	obligationsQuerier  ObligationsQuery
	operationsQuerier   OperationsQuery
	accessQuerier       AccessQuery
}

func NewPolicyQuerier(graphQuerier GraphQuery, prohibitionsQuerier ProhibitionsQuery, obligationsQuerier ObligationsQuery, operationsQuerier OperationsQuery, accessQuerier AccessQuery) PolicyQuerier {
	return PolicyQuerier{
		graphQuerier:        graphQuerier,
		prohibitionsQuerier: prohibitionsQuerier,
		obligationsQuerier:  obligationsQuerier,
		operationsQuerier:   operationsQuerier,
		accessQuerier:       accessQuerier,
	}
}

func (q PolicyQuerier) Access() AccessQuery             { return q.accessQuerier }
func (q PolicyQuerier) Graph() GraphQuery               { return q.graphQuerier }
func (q PolicyQuerier) Prohibitions() ProhibitionsQuery { return q.prohibitionsQuerier }
func (q PolicyQuerier) Obligations() ObligationsQuery   { return q.obligationsQuerier }
func (q PolicyQuerier) Operations() OperationsQuery     { return q.operationsQuerier }

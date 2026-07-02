package query

type PolicyQuery interface {
	Access() AccessQuery
	Graph() GraphQuery
	Prohibitions() ProhibitionsQuery
	Obligations() ObligationsQuery
	Operations() OperationsQuery
}

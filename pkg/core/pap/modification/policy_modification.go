package modification

import "github.com/jtejido/ngac/pkg/core/pap/query"

type PolicyModification interface {
	Graph() GraphModification
	Prohibitions() ProhibitionsModification
	Obligations() ObligationsModification
	Operations() OperationsModification
}

type PAP interface {
	Query() query.PolicyQuery
	Modify() PolicyModification
}

type PolicyMachine = PAP

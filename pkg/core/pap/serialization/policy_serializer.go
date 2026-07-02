package serialization

import (
	"github.com/jtejido/ngac/pkg/core/pap/query"
)

type PolicySerializer interface {
	Serialize(policyQuery query.PolicyQuery) (string, error)
}

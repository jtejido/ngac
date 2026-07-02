package pdp

import (
	"github.com/jtejido/ngac/pkg/core/common/tx"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	"github.com/jtejido/ngac/pkg/core/pap/serialization"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type PolicyMachine interface {
	modification.PolicyMachine
	tx.Transactional

	Query() query.PolicyQuery
	Modify() modification.PolicyModification
	PolicyStore() store.PolicyStore
	Reset() error
	Serialize(serializer serialization.PolicySerializer) (string, error)
	Deserialize(input string, deserializer serialization.PolicyDeserializer) error
}

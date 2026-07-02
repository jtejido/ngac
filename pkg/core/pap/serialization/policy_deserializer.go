package serialization

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type PolicyMachine interface {
	PolicyStore() store.PolicyStore
	Modify() modification.PolicyModification
}

type PolicyDeserializer interface {
	Deserialize(pap PolicyMachine, input string) error
}

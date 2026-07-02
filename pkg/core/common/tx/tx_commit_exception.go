package tx

import (
	"reflect"

	"github.com/jtejido/ngac/pkg/core/common/exception"
)

type TxCommitException struct{ *exception.PMException }

func NewTxCommitException(target, tx any) *TxCommitException {
	return &TxCommitException{PMException: exception.NewPMException(typeName(target) + " cannot commit from an instance of " + typeName(tx))}
}

func typeName(v any) string {
	if v == nil {
		return "<nil>"
	}
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.PkgPath() + "." + t.Name()
}

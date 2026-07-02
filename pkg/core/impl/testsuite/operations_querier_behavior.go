package testsuite

import (
	"reflect"
	"slices"
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
)

func RunOperationsQuerierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("getResourceAccessRights", func(t *testing.T) {
		pap := newPAP(t)

		arset := New("read", "write")
		requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(arset))

		got, err := pap.Query().Operations().GetResourceAccessRights()
		requireNoErr(t, err)
		if !equalAccessRightSet(got, arset) {
			t.Fatalf("resource access rights = %v, want %v", got, arset)
		}

		arset = New("read", "write", "execute")
		requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(arset))

		got, err = pap.Query().Operations().GetResourceAccessRights()
		requireNoErr(t, err)
		if !equalAccessRightSet(got, arset) {
			t.Fatalf("resource access rights = %v, want %v", got, arset)
		}
	})

	t.Run("getOperationNames", func(t *testing.T) {
		pap := newPAP(t)
		op1 := newModifierNoopAdminOperation("op1")
		op2 := newModifierNoopAdminOperation("op2")

		requireNoErr(t, pap.Modify().Operations().CreateOperation(op1))
		requireNoErr(t, pap.Modify().Operations().CreateOperation(op2))

		names, err := pap.Query().Operations().GetOperationNames()
		requireNoErr(t, err)
		if !slices.Contains(names, "op1") || !slices.Contains(names, "op2") {
			t.Fatalf("expected op1 and op2 in operation names, got %v", names)
		}

		op3 := newModifierNoopAdminOperation("op3")
		requireNoErr(t, pap.Plugins().AddOperation(op3))

		names, err = pap.Query().Operations().GetOperationNames()
		requireNoErr(t, err)
		if !slices.Contains(names, "op1") || !slices.Contains(names, "op2") || !slices.Contains(names, "op3") {
			t.Fatalf("expected op1, op2, op3 in operation names, got %v", names)
		}
	})

	t.Run("getOperationSuccess", func(t *testing.T) {
		pap := newPAP(t)
		op1 := newModifierNoopAdminOperation("op1")

		requireNoErr(t, pap.Modify().Operations().CreateOperation(op1))

		got, err := pap.Query().Operations().GetOperation(op1.GetName())
		requireNoErr(t, err)
		if reflect.TypeOf(got) != reflect.TypeOf(op1) {
			t.Fatalf("GetOperation(op1) type = %T, want %T", got, op1)
		}

		op2 := newModifierNoopAdminOperation("op2")
		requireNoErr(t, pap.Plugins().AddOperation(op2))

		got, err = pap.Query().Operations().GetOperation(op2.GetName())
		requireNoErr(t, err)
		if reflect.TypeOf(got) != reflect.TypeOf(op2) {
			t.Fatalf("GetOperation(op2) type = %T, want %T", got, op2)
		}
	})

	t.Run("getOperationDoesNotExist", func(t *testing.T) {
		pap := newPAP(t)

		_, err := pap.Query().Operations().GetOperation("op1")
		requireErrorAs[*exception.OperationDoesNotExistException](t, err)
	})
}

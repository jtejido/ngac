package testsuite

import (
	"reflect"
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
)

func RunRoutinesQuerierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("getRoutineNames", func(t *testing.T) {
		pap := newPAP(t)
		before, err := pap.Query().Operations().GetOperationNames()
		requireNoErr(t, err)

		r1 := newModifierNoopRoutine("r1")
		r2 := newModifierNoopRoutine("r2")
		requireNoErr(t, pap.Modify().Operations().CreateOperation(r1))
		requireNoErr(t, pap.Modify().Operations().CreateOperation(r2))

		names, err := pap.Query().Operations().GetOperationNames()
		requireNoErr(t, err)
		want := append([]string{}, before...)
		want = append(want, "r1", "r2")
		requireSameStringSet(t, want, names)

		r3 := newModifierNoopRoutine("r3")
		requireNoErr(t, pap.Plugins().AddOperation(r3))

		names, err = pap.Query().Operations().GetOperationNames()
		requireNoErr(t, err)
		want = append(want, "r3")
		requireSameStringSet(t, want, names)
	})

	t.Run("getRoutineSuccess", func(t *testing.T) {
		pap := newPAP(t)
		r1 := newModifierNoopRoutine("r1")
		requireNoErr(t, pap.Modify().Operations().CreateOperation(r1))

		got, err := pap.Query().Operations().GetOperation(r1.GetName())
		requireNoErr(t, err)
		if reflect.TypeOf(got) != reflect.TypeOf(r1) {
			t.Fatalf("GetOperation(r1) type = %T, want %T", got, r1)
		}

		r2 := newModifierNoopRoutine("r2")
		requireNoErr(t, pap.Plugins().AddOperation(r2))

		got, err = pap.Query().Operations().GetOperation(r2.GetName())
		requireNoErr(t, err)
		if reflect.TypeOf(got) != reflect.TypeOf(r2) {
			t.Fatalf("GetOperation(r2) type = %T, want %T", got, r2)
		}
	})

	t.Run("getRoutineDoesNotExist", func(t *testing.T) {
		pap := newPAP(t)

		_, err := pap.Query().Operations().GetOperation("r1")
		requireErrorAs[*exception.OperationDoesNotExistException](t, err)
	})
}

func requireSameStringSet(t *testing.T, expected, actual []string) {
	t.Helper()
	if len(expected) != len(actual) {
		t.Fatalf("expected %d names, got %d (%v vs %v)", len(expected), len(actual), expected, actual)
	}
	want := map[string]struct{}{}
	for _, name := range expected {
		want[name] = struct{}{}
	}
	for _, name := range actual {
		if _, ok := want[name]; !ok {
			t.Fatalf("unexpected name %q in %v", name, actual)
		}
		delete(want, name)
	}
	if len(want) != 0 {
		t.Fatalf("missing names %v in %v", want, actual)
	}
}

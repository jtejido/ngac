package testsuite

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func RunOperationsModifierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("SetResourceAccessRights", func(t *testing.T) {
		t.Run("AdminAccessRightExistsException", func(t *testing.T) {
			pap := newPAP(t)
			err := pap.Modify().Operations().SetResourceAccessRights(accessright.New(accessright.AdminGraphNodeCreate.String()))
			requireErrorAs[*exception.AdminAccessRightExistsException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newPAP(t)
			arset := accessright.New("read", "write")
			requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(arset))

			got, err := pap.Query().Operations().GetResourceAccessRights()
			requireNoErr(t, err)
			if !equalAccessRightSet(got, arset) {
				t.Fatalf("resource access rights = %v, want %v", got, arset)
			}
		})
	})

	t.Run("CreateOperation", func(t *testing.T) {
		t.Run("Success", func(t *testing.T) {
			pap := newPAP(t)
			op := newModifierNoopAdminOperation("test")
			requireNoErr(t, pap.Modify().Operations().CreateOperation(op))

			_, err := pap.Query().Operations().GetOperation(op.GetName())
			requireNoErr(t, err)
		})

		t.Run("OperationExists", func(t *testing.T) {
			pap := newPAP(t)
			op := newModifierNoopAdminOperation("test")
			requireNoErr(t, pap.Modify().Operations().CreateOperation(op))

			err := pap.Modify().Operations().CreateOperation(graphop.NewAssignOp())
			requireErrorAs[*exception.OperationExistsException](t, err)

			err = pap.Modify().Operations().CreateOperation(op)
			requireErrorAs[*exception.OperationExistsException](t, err)

			requireNoErr(t, pap.Modify().Operations().DeleteOperation(op.GetName()))
			requireNoErr(t, pap.Plugins().AddOperation(op))
			err = pap.Modify().Operations().CreateOperation(op)
			requireErrorAs[*exception.OperationExistsException](t, err)
		})
	})

	t.Run("CreateRoutine", func(t *testing.T) {
		t.Run("Success", func(t *testing.T) {
			pap := newPAP(t)
			routine1 := newModifierNoopRoutine("routine1")
			requireNoErr(t, pap.Modify().Operations().CreateOperation(routine1))
			requireOperationNamesContain(t, pap, "routine1")
		})

		t.Run("RoutineExists", func(t *testing.T) {
			pap := newPAP(t)
			routine1 := newModifierNoopRoutine("routine1")
			requireNoErr(t, pap.Modify().Operations().CreateOperation(routine1))

			err := pap.Modify().Operations().CreateOperation(routine1)
			requireErrorAs[*exception.OperationExistsException](t, err)

			requireNoErr(t, pap.Modify().Operations().DeleteOperation(routine1.GetName()))
			requireNoErr(t, pap.Plugins().AddOperation(routine1))
			err = pap.Modify().Operations().CreateOperation(routine1)
			requireErrorAs[*exception.OperationExistsException](t, err)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newPAP(t)
			routine1 := newModifierNoopRoutine("routine1")
			routine2 := newModifierNoopRoutine("routine2")
			routine3 := newModifierNoopRoutine("routine3")
			routine4 := newModifierNoopRoutine("routine4")

			requireNoErr(t, pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Operations().CreateOperation(routine1); err != nil {
					return err
				}
				return tx.Modify().Operations().CreateOperation(routine2)
			}))

			err := pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Operations().CreateOperation(routine3); err != nil {
					return err
				}
				if err := tx.Modify().Operations().CreateOperation(routine4); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			requireOperationNamesContain(t, pap, "routine1", "routine2")
			requireOperationNamesNotContain(t, pap, "routine3", "routine4")
		})
	})

	t.Run("DeleteOperation", func(t *testing.T) {
		t.Run("Success", func(t *testing.T) {
			pap := newPAP(t)
			routine1 := newModifierNoopRoutine("routine1")
			requireNoErr(t, pap.Modify().Operations().CreateOperation(routine1))

			requireNoErr(t, pap.Modify().Operations().DeleteOperation("routine1"))
			requireOperationNamesNotContain(t, pap, "routine1")

			requireNoErr(t, pap.Plugins().AddOperation(routine1))
			requireOperationNamesContain(t, pap, "routine1")

			err := pap.Modify().Operations().DeleteOperation(routine1.GetName())
			requireErrorAs[*modification.CannotDeletePluginOperationException](t, err)

			_, err = pap.Query().Operations().GetOperation(routine1.GetName())
			requireNoErr(t, err)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newPAP(t)
			routine1 := newModifierNoopRoutine("routine1")
			routine2 := newModifierNoopRoutine("routine2")
			requireNoErr(t, pap.Modify().Operations().CreateOperation(routine1))
			requireNoErr(t, pap.Modify().Operations().CreateOperation(routine2))

			err := pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Operations().DeleteOperation("routine1"); err != nil {
					return err
				}
				if err := tx.Modify().Operations().DeleteOperation("routine2"); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			requireOperationNamesContain(t, pap, "routine1", "routine2")
		})

		t.Run("CannotDeleteBuiltinOperation", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErr(t, pap.Modify().Operations().DeleteOperation("assign"))
			_, err := pap.Query().Operations().GetOperation("assign")
			requireNoErr(t, err)
		})
	})
}

func newModifierNoopAdminOperation(name string) operation.AdminOperation {
	op := operation.AdminOperation{Operation: operation.NewOperation(name, typepkg.VOID_TYPE, nil, nil)}
	op.Operation.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

func newModifierNoopRoutine(name string) operation.Routine {
	op := operation.Routine{Operation: operation.NewOperation(name, typepkg.VOID_TYPE, nil, nil)}
	op.Operation.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

func requireOperationNamesContain(t *testing.T, pap *corepap.PAP, names ...string) {
	t.Helper()
	got, err := pap.Query().Operations().GetOperationNames()
	requireNoErr(t, err)
	for _, name := range names {
		if !slices.Contains(got, name) {
			t.Fatalf("expected operation names %v to contain %q", got, name)
		}
	}
}

func requireOperationNamesNotContain(t *testing.T, pap *corepap.PAP, names ...string) {
	t.Helper()
	got, err := pap.Query().Operations().GetOperationNames()
	requireNoErr(t, err)
	for _, name := range names {
		if slices.Contains(got, name) {
			t.Fatalf("expected operation names %v not to contain %q", got, name)
		}
	}
}

func equalAccessRightSet(a, b accessright.AccessRightSet) bool {
	if len(a) != len(b) {
		return false
	}
	for ar := range a {
		if !b.Contains(ar) {
			return false
		}
	}
	return true
}

func requireNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireErrorAs[T error](t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error %T, got nil", *new(T))
	}
	pmExceptionType := reflect.TypeOf((*exception.PMException)(nil))
	var zero T
	if reflect.TypeOf(zero) == pmExceptionType {
		return
	}
	var target T
	if !errors.As(err, &target) {
		t.Fatalf("expected error assignable to %T, got %T (%v)", target, err, err)
	}
}

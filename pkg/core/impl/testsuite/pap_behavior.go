package testsuite

import (
	"reflect"
	"slices"
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	papquery "github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func RunPAPBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("adminPolicyCreatedInConstructor", func(t *testing.T) {
		pap := newPAP(t)
		requireAdminPolicy(t, pap)
	})

	t.Run("resetInitializesAdminPolicy", func(t *testing.T) {
		pap := newPAP(t)

		if err := pap.Reset(); err != nil {
			t.Fatalf("Reset() error = %v", err)
		}

		requireAdminPolicy(t, pap)
	})

	t.Run("tx", func(t *testing.T) {
		pap := newPAP(t)

		if err := pap.BeginTx(); err != nil {
			t.Fatalf("BeginTx() error = %v", err)
		}
		pcID, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		if err != nil {
			t.Fatalf("CreatePolicyClass() error = %v", err)
		}
		oaID, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pcID})
		if err != nil {
			t.Fatalf("CreateObjectAttribute() error = %v", err)
		}
		uaID, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pcID})
		if err != nil {
			t.Fatalf("CreateUserAttribute() error = %v", err)
		}
		if err := pap.Modify().Graph().Associate(uaID, oaID, accessright.New()); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}
		if err := pap.Commit(); err != nil {
			t.Fatalf("Commit() error = %v", err)
		}

		requireNodeExists(t, pap, "pc1")
		requireNodeExists(t, pap, "oa1")
		requireNodeExists(t, pap, "ua1")

		associations, err := pap.Query().Graph().GetAssociationsWithSource(uaID)
		if err != nil {
			t.Fatalf("GetAssociationsWithSource() error = %v", err)
		}
		if len(associations) != 1 {
			t.Fatalf("expected 1 association, got %d", len(associations))
		}
		requireAssociationEqual(t, papgraph.NewAssociation(uaID, oaID, accessright.New()), associations[0])

		if err := pap.BeginTx(); err != nil {
			t.Fatalf("BeginTx() error = %v", err)
		}
		if err := pap.Modify().Graph().DeleteNode(uaID); err != nil {
			t.Fatalf("DeleteNode() error = %v", err)
		}
		if err := pap.Rollback(); err != nil {
			t.Fatalf("Rollback() error = %v", err)
		}

		exists, err := pap.Query().Graph().NodeExistsByID(uaID)
		if err != nil {
			t.Fatalf("NodeExistsByID() error = %v", err)
		}
		if !exists {
			t.Fatal("expected ua1 to still exist after rollback")
		}
	})

	t.Run("pluginRegistry", func(t *testing.T) {
		pap := newPAP(t)

		adminOp := newNoopAdminOperation("op1")
		if err := pap.Plugins().AddOperation(adminOp); err != nil {
			t.Fatalf("AddOperation(adminOp) error = %v", err)
		}

		routine := newNoopRoutine("routine1")
		if err := pap.Plugins().AddOperation(routine); err != nil {
			t.Fatalf("AddOperation(routine) error = %v", err)
		}

		names := pap.Plugins().GetOperationNames()
		if !slices.Contains(names, "op1") || !slices.Contains(names, "routine1") {
			t.Fatalf("expected plugin registry names to contain op1 and routine1, got %v", names)
		}

		queryNames, err := pap.Query().Operations().GetOperationNames()
		if err != nil {
			t.Fatalf("GetOperationNames() error = %v", err)
		}
		if !slices.Contains(queryNames, "op1") || !slices.Contains(queryNames, "routine1") {
			t.Fatalf("expected operations query names to contain op1 and routine1, got %v", queryNames)
		}

		gotAdminOp, err := pap.Query().Operations().GetOperation("op1")
		if err != nil {
			t.Fatalf("GetOperation(op1) error = %v", err)
		}
		if reflect.TypeOf(gotAdminOp) != reflect.TypeOf(adminOp) {
			t.Fatalf("GetOperation(op1) type = %T, want %T", gotAdminOp, adminOp)
		}

		gotRoutine, err := pap.Query().Operations().GetOperation("routine1")
		if err != nil {
			t.Fatalf("GetOperation(routine1) error = %v", err)
		}
		if reflect.TypeOf(gotRoutine) != reflect.TypeOf(routine) {
			t.Fatalf("GetOperation(routine1) type = %T, want %T", gotRoutine, routine)
		}
	})

	t.Run("pluginExistsCausesAddOperationToFail", func(t *testing.T) {
		pap := newPAP(t)
		op := newNoopResourceOperation("a")

		if err := pap.Plugins().AddOperation(op); err != nil {
			t.Fatalf("AddOperation(plugin) error = %v", err)
		}

		err := pap.Modify().Operations().CreateOperation(op)
		if err == nil {
			t.Fatal("expected CreateOperation() to fail for plugin duplicate")
		}
		if _, ok := err.(*exception.OperationExistsException); !ok {
			t.Fatalf("expected OperationExistsException, got %T", err)
		}
	})

	t.Run("operationExistsCausesPluginAddOperationToFail", func(t *testing.T) {
		pap := newPAP(t)
		op := newNoopResourceOperation("a")

		if err := pap.Modify().Operations().CreateOperation(op); err != nil {
			t.Fatalf("CreateOperation() error = %v", err)
		}

		err := pap.Plugins().AddOperation(op)
		if err == nil {
			t.Fatal("expected AddOperation() to fail for stored duplicate")
		}
		if _, ok := err.(*exception.OperationExistsException); !ok {
			t.Fatalf("expected OperationExistsException, got %T", err)
		}
	})
}

func requireAdminPolicy(t *testing.T, pap *corepap.PAP) {
	t.Helper()

	exists, err := pap.Query().Graph().NodeExistsByID(admin.PMAdminPC.NodeID())
	if err != nil {
		t.Fatalf("NodeExistsByID(PMAdminPC) error = %v", err)
	}
	if !exists {
		t.Fatal("expected PM admin policy class to exist")
	}

	ascendants, err := pap.Query().Graph().GetAdjacentAscendants(admin.PMAdminPC.NodeID())
	if err != nil {
		t.Fatalf("GetAdjacentAscendants(PMAdminPC) error = %v", err)
	}
	if len(ascendants) != 1 || ascendants[0] != admin.PMAdminBaseOA.NodeID() {
		t.Fatalf("expected PMAdminPC ascendants [%d], got %v", admin.PMAdminBaseOA.NodeID(), ascendants)
	}

	exists, err = pap.Query().Graph().NodeExistsByID(admin.PMAdminBaseOA.NodeID())
	if err != nil {
		t.Fatalf("NodeExistsByID(PMAdminBaseOA) error = %v", err)
	}
	if !exists {
		t.Fatal("expected PM admin base OA to exist")
	}

	descendants, err := pap.Query().Graph().GetAdjacentDescendants(admin.PMAdminBaseOA.NodeID())
	if err != nil {
		t.Fatalf("GetAdjacentDescendants(PMAdminBaseOA) error = %v", err)
	}
	if len(descendants) != 1 || descendants[0] != admin.PMAdminPC.NodeID() {
		t.Fatalf("expected PMAdminBaseOA descendants [%d], got %v", admin.PMAdminPC.NodeID(), descendants)
	}
}

func requireNodeExists(t *testing.T, pap *corepap.PAP, name string) {
	t.Helper()
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if !exists {
		t.Fatalf("expected node %q to exist", name)
	}
}

func requireAssociationEqual(t *testing.T, expected, actual papgraph.Association) {
	t.Helper()
	if expected.Source() != actual.Source() || expected.Target() != actual.Target() {
		t.Fatalf("expected association (%d -> %d), got (%d -> %d)", expected.Source(), expected.Target(), actual.Source(), actual.Target())
	}
	if len(expected.AccessRightSet()) != len(actual.AccessRightSet()) {
		t.Fatalf("expected access right set %v, got %v", expected.AccessRightSet(), actual.AccessRightSet())
	}
	for ar := range expected.AccessRightSet() {
		if !actual.AccessRightSet().Contains(ar) {
			t.Fatalf("expected access right %q in %v", ar, actual.AccessRightSet())
		}
	}
}

func newNoopAdminOperation(name string) operation.AdminOperation {
	op := operation.AdminOperation{Operation: operation.NewOperation(name, typepkg.VOID_TYPE, nil, nil)}
	op.Operation.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

func newNoopResourceOperation(name string) operation.ResourceOperation {
	op := operation.ResourceOperation{Operation: operation.NewOperation(name, typepkg.VOID_TYPE, nil, nil)}
	op.WithExecutor(func(_ papquery.PolicyQuery, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

func newNoopRoutine(name string) operation.Routine {
	op := operation.Routine{Operation: operation.NewOperation(name, typepkg.VOID_TYPE, nil, nil)}
	op.Operation.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

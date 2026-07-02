package modification_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papmod "github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestOperationsModificationAdjudicator(t *testing.T) {
	t.Run("setResourceAccessRights", func(t *testing.T) {
		pap, u1, u2 := newOperationsModificationTestPAP(t)
		okTx := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		failTx := pdp.NewPDPTx(context.UserNodeByID(u2), pap)

		if err := okTx.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
			t.Fatalf("SetResourceAccessRights() error = %v", err)
		}
		got, err := pap.Query().Operations().GetResourceAccessRights()
		if err != nil {
			t.Fatalf("GetResourceAccessRights() error = %v", err)
		}
		if len(got) != 1 || !got.Contains("read") {
			t.Fatalf("GetResourceAccessRights() = %v, want %v", got, accessright.New("read"))
		}
		if err := failTx.Modify().Operations().SetResourceAccessRights(accessright.New("write")); err == nil {
			t.Fatal("expected unauthorized SetResourceAccessRights error")
		}
	})

	t.Run("createAndDeleteAdminOperation", func(t *testing.T) {
		pap, u1, u2 := newOperationsModificationTestPAP(t)
		okTx := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		failTx := pdp.NewPDPTx(context.UserNodeByID(u2), pap)

		op := operation.NewAdminOperation("op1", typepkg.VOID_TYPE, nil, nil)
		op.Operation.WithExecutor(func(_ papmod.PolicyMachine, _ context.UserContext, _ arg.Args) (any, error) {
			return nil, nil
		})

		if err := okTx.Modify().Operations().CreateOperation(op); err != nil {
			t.Fatalf("CreateOperation(op1) error = %v", err)
		}
		if _, err := pap.Query().Operations().GetOperation("op1"); err != nil {
			t.Fatalf("GetOperation(op1) error = %v", err)
		}
		if err := failTx.Modify().Operations().CreateOperation(op); err == nil {
			t.Fatal("expected unauthorized CreateOperation error")
		}

		if err := okTx.Modify().Operations().DeleteOperation("op1"); err != nil {
			t.Fatalf("DeleteOperation(op1) error = %v", err)
		}
		if exists, err := pap.Query().Operations().OperationExists("op1"); err != nil {
			t.Fatalf("OperationExists(op1) error = %v", err)
		} else if exists {
			t.Fatal("expected op1 to be deleted")
		}
		if err := failTx.Modify().Operations().DeleteOperation("op1"); err == nil {
			t.Fatal("expected unauthorized DeleteOperation error")
		}
	})

	t.Run("createRoutine", func(t *testing.T) {
		pap, u1, u2 := newOperationsModificationTestPAP(t)
		okTx := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		failTx := pdp.NewPDPTx(context.UserNodeByID(u2), pap)

		routine := operation.Routine{Operation: operation.NewOperation("routine1", typepkg.VOID_TYPE, nil, nil)}
		routine.Operation.WithExecutor(func(_ papmod.PolicyMachine, _ context.UserContext, _ arg.Args) (any, error) {
			return nil, nil
		})

		if err := okTx.Modify().Operations().CreateOperation(routine); err != nil {
			t.Fatalf("CreateOperation(routine1) error = %v", err)
		}
		if _, err := pap.Query().Operations().GetOperation("routine1"); err != nil {
			t.Fatalf("GetOperation(routine1) error = %v", err)
		}
		if err := failTx.Modify().Operations().CreateOperation(routine); err == nil {
			t.Fatal("expected unauthorized CreateOperation(routine1) error")
		}
	})
}

func newOperationsModificationTestPAP(t *testing.T) (*util.TestPAP, int64, int64) {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}

	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass() error = %v", err)
	}
	ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute() error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New(accessright.AdminWildcard.String())); err != nil {
		t.Fatalf("Associate(ua1, oa1) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New(accessright.AdminWildcard.String())); err != nil {
		t.Fatalf("Associate(ua1, PMAdminBaseOA) error = %v", err)
	}
	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	if err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	u2, err := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
	if err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1}); err != nil {
		t.Fatalf("CreateObject(o1) error = %v", err)
	}

	return pap, u1, u2
}

package obligation_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/obligation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestCreateObligationOp(t *testing.T) {
	t.Run("Metadata", func(t *testing.T) {
		op := obligation.NewCreateObligationOp()
		if op.GetName() != "create_obligation" {
			t.Fatalf("expected name create_obligation, got %q", op.GetName())
		}
		if op.GetReturnType().Name() != typepkg.VOID_TYPE.Name() {
			t.Fatalf("expected void return type %q, got %q", typepkg.VOID_TYPE.Name(), op.GetReturnType().Name())
		}
		params := op.GetFormalParameters()
		if len(params) != 4 {
			t.Fatalf("expected 4 parameters, got %d", len(params))
		}
		expected := []string{"author", "name", "event_pattern", "obligation_response"}
		for i, name := range expected {
			if params[i].Name() != name {
				t.Fatalf("expected parameter %d to be %q, got %q", i, name, params[i].Name())
			}
		}
		if len(op.GetRequiredCapabilities()) == 0 {
			t.Fatal("expected required capabilities")
		}
	})

	t.Run("CanExecuteWhenAuthorized", func(t *testing.T) {
		pap := newObligationOperationTestPAP(t)
		ids := setupCreateObligationAuthorizationFixture(t, pap, true)

		op := obligation.NewCreateObligationOp()
		if err := op.CanExecute(pap, policyctx.UserNodeByID(ids["u1"]), arg.NewArgs()); err != nil {
			t.Fatalf("CanExecute() error = %v", err)
		}
	})

	t.Run("CanExecuteWhenUnauthorized", func(t *testing.T) {
		pap := newObligationOperationTestPAP(t)
		ids := setupCreateObligationAuthorizationFixture(t, pap, false)

		op := obligation.NewCreateObligationOp()
		err := op.CanExecute(pap, policyctx.UserNodeByID(ids["u2"]), arg.NewArgs())
		if err == nil {
			t.Fatal("expected unauthorized error")
		}
		if _, ok := err.(*pdp.UnauthorizedException); !ok {
			t.Fatalf("expected UnauthorizedException, got %T", err)
		}
	})
}

func newObligationOperationTestPAP(t *testing.T) *coremempap.MemoryPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap.MemoryPAP
}

func setupCreateObligationAuthorizationFixture(t *testing.T, pap *coremempap.MemoryPAP, authorized bool) map[string]int64 {
	t.Helper()
	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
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
	if authorized {
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminObligations.NodeID(), accessright.New(accessright.AdminObligationCreate.String())); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}
	} else {
		if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}
	}
	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	if err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	u2, err := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
	if err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}
	return map[string]int64{"u1": u1, "u2": u2}
}

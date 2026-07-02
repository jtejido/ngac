package graph_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestAssignOp(t *testing.T) {
	t.Run("Metadata", func(t *testing.T) {
		op := graph.NewAssignOp()
		if op.GetName() != "assign" {
			t.Fatalf("expected name assign, got %q", op.GetName())
		}
		if op.GetReturnType().Name() != typepkg.VOID_TYPE.Name() {
			t.Fatalf("expected void return type %q, got %q", typepkg.VOID_TYPE.Name(), op.GetReturnType().Name())
		}
		params := op.GetFormalParameters()
		if len(params) != 2 {
			t.Fatalf("expected 2 parameters, got %d", len(params))
		}
		if params[0].Name() != "ascendant" || params[1].Name() != "descendants" {
			t.Fatalf("unexpected parameter names: %q %q", params[0].Name(), params[1].Name())
		}
		if len(op.GetRequiredCapabilities()) == 0 {
			t.Fatal("expected required capabilities")
		}
	})

	t.Run("CanExecuteWhenAuthorized", func(t *testing.T) {
		pap := newOperationTestPAP(t)
		ids := setupAssignAuthorizationFixture(t, pap, true)

		op := graph.NewAssignOp()
		args, err := op.ValidateArgs(map[string]any{
			"ascendant":   ids["o1"],
			"descendants": []int64{ids["oa1"]},
		})
		if err != nil {
			t.Fatalf("ValidateArgs() error = %v", err)
		}
		if err := op.CanExecute(pap, policyctx.UserNodeByID(ids["u1"]), args); err != nil {
			t.Fatalf("CanExecute() error = %v", err)
		}
	})

	t.Run("CanExecuteWhenUnauthorized", func(t *testing.T) {
		pap := newOperationTestPAP(t)
		ids := setupAssignAuthorizationFixture(t, pap, false)

		op := graph.NewAssignOp()
		args, err := op.ValidateArgs(map[string]any{
			"ascendant":   ids["o1"],
			"descendants": []int64{ids["oa1"]},
		})
		if err != nil {
			t.Fatalf("ValidateArgs() error = %v", err)
		}
		err = op.CanExecute(pap, policyctx.UserNodeByID(ids["u2"]), args)
		if err == nil {
			t.Fatal("expected unauthorized error")
		}
		if _, ok := err.(*pdp.UnauthorizedException); !ok {
			t.Fatalf("expected UnauthorizedException, got %T", err)
		}
	})
}

func newOperationTestPAP(t *testing.T) *coremempap.MemoryPAP {
	t.Helper()
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	pap.WithIDGenerator(util.TestIDGenerator{})
	return pap
}

func setupAssignAuthorizationFixture(t *testing.T, pap *coremempap.MemoryPAP, authorized bool) map[string]int64 {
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
		if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("admin:graph:assignment:ascendant:create", "admin:graph:assignment:descendant:create")); err != nil {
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
	o1, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
	if err != nil {
		t.Fatalf("CreateObject() error = %v", err)
	}
	return map[string]int64{"ua1": ua1, "ua2": ua2, "oa1": oa1, "u1": u1, "u2": u2, "o1": o1}
}

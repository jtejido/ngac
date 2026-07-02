package graph_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
)

func TestAssociateOp(t *testing.T) {
	t.Run("Metadata", func(t *testing.T) {
		op := graph.NewAssociateOp()
		if op.GetName() != "associate" {
			t.Fatalf("expected name associate, got %q", op.GetName())
		}
		if op.GetReturnType().Name() != typepkg.VOID_TYPE.Name() {
			t.Fatalf("expected void return type %q, got %q", typepkg.VOID_TYPE.Name(), op.GetReturnType().Name())
		}
		params := op.GetFormalParameters()
		if len(params) != 3 {
			t.Fatalf("expected 3 parameters, got %d", len(params))
		}
		if params[0].Name() != "ua" || params[1].Name() != "target" || params[2].Name() != "arset" {
			t.Fatalf("unexpected parameter names: %q %q %q", params[0].Name(), params[1].Name(), params[2].Name())
		}
		if len(op.GetRequiredCapabilities()) == 0 {
			t.Fatal("expected required capabilities")
		}
	})

	t.Run("CanExecuteWhenAuthorized", func(t *testing.T) {
		pap := newOperationTestPAP(t)
		ids := setupAssociateAuthorizationFixture(t, pap, true)

		op := graph.NewAssociateOp()
		args, err := op.ValidateArgs(map[string]any{
			"ua":     ids["ua2"],
			"target": ids["oa1"],
			"arset":  []string{"read"},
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
		ids := setupAssociateAuthorizationFixture(t, pap, false)

		op := graph.NewAssociateOp()
		args, err := op.ValidateArgs(map[string]any{
			"ua":     ids["ua2"],
			"target": ids["oa1"],
			"arset":  []string{"read"},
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

func setupAssociateAuthorizationFixture(t *testing.T, pap *coremempap.MemoryPAP, authorized bool) map[string]int64 {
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
		if err := pap.Modify().Graph().Associate(ua1, ua2, accessright.New("admin:graph:association:ua:create")); err != nil {
			t.Fatalf("Associate(ua rights) error = %v", err)
		}
		if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("admin:graph:association:target:create")); err != nil {
			t.Fatalf("Associate(target rights) error = %v", err)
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
	return map[string]int64{"ua1": ua1, "ua2": ua2, "oa1": oa1, "u1": u1, "u2": u2}
}

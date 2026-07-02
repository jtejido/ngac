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

func TestCreateObjectAttributeOp(t *testing.T) {
	t.Run("Metadata", func(t *testing.T) {
		op := graph.NewCreateObjectAttributeOp()
		if op.GetName() != "create_object_attribute" {
			t.Fatalf("GetName() = %q, want %q", op.GetName(), "create_object_attribute")
		}
		if op.GetReturnType().Name() != typepkg.LONG_TYPE.Name() {
			t.Fatalf("GetReturnType() = %q, want %q", op.GetReturnType().Name(), typepkg.LONG_TYPE.Name())
		}
		params := op.GetFormalParameters()
		if len(params) != 2 {
			t.Fatalf("len(GetFormalParameters()) = %d, want 2", len(params))
		}
		if params[0].Name() != "name" {
			t.Fatalf("param[0].Name() = %q, want %q", params[0].Name(), "name")
		}
		if params[1].Name() != "descendants" {
			t.Fatalf("param[1].Name() = %q, want %q", params[1].Name(), "descendants")
		}
		if len(op.GetRequiredCapabilities()) == 0 {
			t.Fatal("GetRequiredCapabilities() returned no capabilities")
		}
	})

	t.Run("CanExecuteWhenAuthorized", func(t *testing.T) {
		pap := newOperationTestPAP(t)
		ids := setupCreateObjectAttributeAuthorizedFixture(t, pap)

		op := graph.NewCreateObjectAttributeOp()
		args, err := op.ValidateArgs(map[string]any{
			"name":        "oa2",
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
		ids := setupCreateObjectAttributeUnauthorizedFixture(t, pap)

		op := graph.NewCreateObjectAttributeOp()
		args, err := op.ValidateArgs(map[string]any{
			"name":        "oa2",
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
			t.Fatalf("CanExecute() error = %T, want *pdp.UnauthorizedException", err)
		}
	})
}

func setupCreateObjectAttributeAuthorizedFixture(t *testing.T, pap *coremempap.MemoryPAP) map[string]int64 {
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
		t.Fatalf("CreateUserAttribute() error = %v", err)
	}
	oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute() error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("admin:graph:node:create")); err != nil {
		t.Fatalf("Associate() error = %v", err)
	}
	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	return map[string]int64{"u1": u1, "oa1": oa1}
}

func setupCreateObjectAttributeUnauthorizedFixture(t *testing.T, pap *coremempap.MemoryPAP) map[string]int64 {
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
	if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")); err != nil {
		t.Fatalf("Associate() error = %v", err)
	}
	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	if err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	u2, err := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
	if err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}
	return map[string]int64{"u1": u1, "u2": u2, "oa1": oa1}
}

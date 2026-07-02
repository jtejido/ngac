package operationops_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	operationops "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestCreateOperationOp(t *testing.T) {
	t.Run("Metadata", func(t *testing.T) {
		op := operationops.NewCreateOperationOp()
		if op.GetName() != "create_operation" {
			t.Fatalf("expected name create_operation, got %q", op.GetName())
		}
		if op.GetReturnType().Name() != typepkg.VOID_TYPE.Name() {
			t.Fatalf("expected void return type %q, got %q", typepkg.VOID_TYPE.Name(), op.GetReturnType().Name())
		}
		params := op.GetFormalParameters()
		if len(params) != 1 {
			t.Fatalf("expected 1 parameter, got %d", len(params))
		}
		if params[0].Name() != "operation" {
			t.Fatalf("expected operation parameter, got %q", params[0].Name())
		}
		if len(op.GetRequiredCapabilities()) == 0 {
			t.Fatal("expected required capabilities")
		}
	})

	t.Run("CanExecuteWhenAuthorized", func(t *testing.T) {
		pap := newCreateOperationTestPAP(t)
		ids := setupCreateOperationAuthorizationFixture(t, pap, true, true)

		testOp := dummyOpWithReqCapOnNode(admin.PMAdminBaseOA.NodeName())
		op := operationops.NewCreateOperationOp()
		args, err := op.ValidateArgs(map[string]any{"operation": testOp})
		if err != nil {
			t.Fatalf("ValidateArgs() error = %v", err)
		}
		if err := op.CanExecute(pap, policyctx.UserNodeByID(ids["u1"]), args); err != nil {
			t.Fatalf("CanExecute() error = %v", err)
		}
	})

	t.Run("CanExecuteWhenUnauthorized", func(t *testing.T) {
		pap := newCreateOperationTestPAP(t)
		ids := setupCreateOperationAuthorizationFixture(t, pap, false, false)

		testOp := dummyOpWithReqCapOnNode(admin.PMAdminBaseOA.NodeName())
		op := operationops.NewCreateOperationOp()
		args, err := op.ValidateArgs(map[string]any{"operation": testOp})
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

	t.Run("CanExecuteWithOperationHavingNoReqCaps", func(t *testing.T) {
		pap := newCreateOperationTestPAP(t)
		ids := setupCreateOperationAuthorizationFixture(t, pap, true, false)

		testOp := dummyOpNoReqCaps()
		op := operationops.NewCreateOperationOp()
		args, err := op.ValidateArgs(map[string]any{"operation": testOp})
		if err != nil {
			t.Fatalf("ValidateArgs() error = %v", err)
		}
		if err := op.CanExecute(pap, policyctx.UserNodeByID(ids["u1"]), args); err != nil {
			t.Fatalf("CanExecute() error = %v", err)
		}
	})
}

func newCreateOperationTestPAP(t *testing.T) *coremempap.MemoryPAP {
	t.Helper()
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	pap.WithIDGenerator(util.TestIDGenerator{})
	return pap
}

func setupCreateOperationAuthorizationFixture(t *testing.T, pap *coremempap.MemoryPAP, authorized bool, setResourceRights bool) map[string]int64 {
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
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminOperations.NodeID(), accessright.New("admin:operation:create")); err != nil {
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

func dummyOpWithReqCapOnNode(nodeName string) operation.AdminOperation {
	op := operation.NewAdminOperation(
		"dummy_op",
		typepkg.VOID_TYPE,
		nil,
		[]reqcap.RequiredCapability{
			reqcap.NewRequiredCapability(reqcap.NewRequiredPrivilegeOnNode(nodeName, accessright.NewAdmin(accessright.AdminGraphNodeCreate))),
		},
	)
	op.Operation.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

func dummyOpNoReqCaps() operation.AdminOperation {
	op := operation.NewAdminOperation("dummy_op_no_reqcaps", typepkg.VOID_TYPE, nil, nil)
	op.Operation.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

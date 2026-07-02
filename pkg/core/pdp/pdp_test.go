package pdp_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/pdp/adjudication"
	"github.com/jtejido/ngac/pkg/core/pdp/bootstrap"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestPDP(t *testing.T) {
	t.Run("runTx", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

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
		if _, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1}); err != nil {
			t.Fatalf("CreateObjectAttribute(oa2) error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1}); err != nil {
			t.Fatalf("CreateUser() error = %v", err)
		}

		_, err = p.RunTx(context.UserNodeByName("u1"), func(tx *pdp.PDPTx) (any, error) {
			return nil, tx.Modify().Graph().Associate(ua1, oa1, accessright.New(accessright.AdminGraphNodeCreate.String()))
		})
		if err == nil {
			t.Fatal("expected unauthorized error")
		}
		if err.Error() != "{user: u1} cannot perform operation associate" {
			t.Fatalf("RunTx() error = %q", err.Error())
		}

		requireNodeExists(t, pap, "pc1")
		requireNodeExists(t, pap, "oa1")
	})

	t.Run("bootstrapWithAdminPolicyOnly", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

		err := p.Bootstrap(bootstrapFunc(func(pm modification.PolicyMachine) error {
			pc1, err := pm.Modify().Graph().CreatePolicyClass("pc1")
			if err != nil {
				return err
			}
			ua1, err := pm.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			if err != nil {
				return err
			}
			_, err = pm.Modify().Graph().CreateUser("u1", []int64{ua1})
			return err
		}))
		if err != nil {
			t.Fatalf("Bootstrap() error = %v", err)
		}

		requireAdminPolicy(t, pap)
		requireNodeExists(t, pap, "pc1")
	})

	t.Run("bootstrapWithExistingPolicyThrowsException", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

		if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
			t.Fatalf("CreatePolicyClass() error = %v", err)
		}
		err := p.Bootstrap(bootstrapFunc(func(pm modification.PolicyMachine) error { return nil }))
		if _, ok := err.(*exception.BootstrapExistingPolicyException); !ok {
			t.Fatalf("Bootstrap() error = %T, want *exception.BootstrapExistingPolicyException", err)
		}

		if err := pap.Reset(); err != nil {
			t.Fatalf("Reset() error = %v", err)
		}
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
		u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		if err != nil {
			t.Fatalf("CreateUser() error = %v", err)
		}
		oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		if err != nil {
			t.Fatalf("CreateObjectAttribute() error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1}); err != nil {
			t.Fatalf("CreateObject() error = %v", err)
		}
		if err := pap.Modify().Prohibitions().CreateNodeProhibition("pro1", u1, accessright.New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, true); err != nil {
			t.Fatalf("CreateNodeProhibition() error = %v", err)
		}
		err = p.Bootstrap(bootstrapFunc(func(pm modification.PolicyMachine) error { return nil }))
		if _, ok := err.(*exception.BootstrapExistingPolicyException); !ok {
			t.Fatalf("Bootstrap() after prohibition error = %T, want *exception.BootstrapExistingPolicyException", err)
		}
		if err := pap.Modify().Obligations().CreateObligation(context.UserNodeByID(u1), "obl1", event.NewEventPattern(struct{}{}, struct{}{}), response.NewObligationResponse("evt", nil)); err != nil {
			t.Fatalf("CreateObligation() error = %v", err)
		}
		err = p.Bootstrap(bootstrapFunc(func(pm modification.PolicyMachine) error { return nil }))
		if _, ok := err.(*exception.BootstrapExistingPolicyException); !ok {
			t.Fatalf("Bootstrap() after obligation error = %T, want *exception.BootstrapExistingPolicyException", err)
		}
	})

	t.Run("rollback", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New("*")); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}

		_, err := p.RunTx(context.UserNodeByID(u1), func(tx *pdp.PDPTx) (any, error) {
			pc2, err := tx.Modify().Graph().CreatePolicyClass("pc2")
			if err != nil {
				return nil, err
			}
			_, err = tx.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc2})
			return nil, err
		})
		if _, ok := err.(*exception.NodeNameExistsException); !ok {
			t.Fatalf("RunTx() error = %T, want *exception.NodeNameExistsException", err)
		}

		requireNodeExists(t, pap, "pc1")
		requireNodeExists(t, pap, "ua1")
		requireNodeExists(t, pap, "oa1")
		requireNodeNotExists(t, pap, "pc2")
	})

	t.Run("adjudicateOperation", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		u2, _ := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminPolicyClasses.NodeID(), accessright.New(accessright.AdminGraphNodeCreate.String())); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}

		op := operation.NewAdminOperationOnNode("op1", typepkg.STRING_TYPE, nil, admin.PMAdminPolicyClasses, accessright.AdminGraphNodeCreate)
		op.Operation.WithExecutor(func(pm modification.PolicyMachine, _ context.UserContext, _ arg.Args) (any, error) {
			if _, err := pm.Modify().Graph().CreatePolicyClass("test"); err != nil {
				return nil, err
			}
			return "test", nil
		})
		if err := pap.Modify().Operations().CreateOperation(op); err != nil {
			t.Fatalf("CreateOperation(op1) error = %v", err)
		}

		resp, err := p.AdjudicateOperation(context.UserNodeByID(u1), "op1", map[string]any{})
		if err != nil {
			t.Fatalf("AdjudicateOperation(op1) error = %v", err)
		}
		if resp != "test" {
			t.Fatalf("AdjudicateOperation(op1) = %#v, want %q", resp, "test")
		}
		_, err = p.AdjudicateOperation(context.UserNodeByID(u2), "op1", map[string]any{})
		if _, ok := err.(*pdp.UnauthorizedException); !ok {
			t.Fatalf("AdjudicateOperation(op1) error = %T, want *pdp.UnauthorizedException", err)
		}
	})

	t.Run("adjudicateOperationDoesNotExist", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1})

		_, err := p.AdjudicateOperation(context.UserNodeByName("u1"), "op1", map[string]any{})
		if _, ok := err.(*exception.OperationDoesNotExistException); !ok {
			t.Fatalf("AdjudicateOperation(op1) error = %T, want *exception.OperationDoesNotExistException", err)
		}
	})

	t.Run("adjudicateRoutine", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		u2, _ := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminPolicyClasses.NodeID(), accessright.New(accessright.AdminGraphNodeCreate.String())); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}

		nameParam := operation.NameParam
		routine := operation.Routine{Operation: operation.NewOperation("routine1", typepkg.STRING_TYPE, []param.FormalParameter{nameParam}, nil)}
		routine.Operation.WithExecutor(func(pm modification.PolicyMachine, _ context.UserContext, args arg.Args) (any, error) {
			name, err := args.Get(nameParam)
			if err != nil {
				return nil, err
			}
			if _, err := pm.Modify().Graph().CreatePolicyClass(name.(string)); err != nil {
				return nil, err
			}
			return "test1", nil
		})
		if err := pap.Modify().Operations().CreateOperation(routine); err != nil {
			t.Fatalf("CreateOperation(routine1) error = %v", err)
		}

		resp, err := p.AdjudicateOperation(context.UserNodeByID(u1), "routine1", map[string]any{"name": "test"})
		if err != nil {
			t.Fatalf("AdjudicateOperation(routine1) error = %v", err)
		}
		if resp != "test1" {
			t.Fatalf("AdjudicateOperation(routine1) = %#v, want %q", resp, "test1")
		}
		requireNodeExists(t, pap, "test")

		err = p.AdjudicateRoutine(context.UserNodeByID(u1), []adjudication.OperationRequest{{Op: "routine1", Args: map[string]any{"name": "test2"}}})
		if err != nil {
			t.Fatalf("AdjudicateRoutine() error = %v", err)
		}
		requireNodeExists(t, pap, "test2")

		_, err = p.AdjudicateOperation(context.UserNodeByID(u2), "routine1", map[string]any{"name": "test3"})
		if _, ok := err.(*pdp.UnauthorizedException); !ok {
			t.Fatalf("AdjudicateOperation(routine1) error = %T, want *pdp.UnauthorizedException", err)
		}
	})
}

type bootstrapFunc func(modification.PolicyMachine) error

func (f bootstrapFunc) Bootstrap(pm modification.PolicyMachine) error { return f(pm) }

func newPDPTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func requireAdminPolicy(t *testing.T, pap *util.TestPAP) {
	t.Helper()
	for _, id := range []int64{admin.PMAdminPC.NodeID(), admin.PMAdminBaseOA.NodeID()} {
		exists, err := pap.Query().Graph().NodeExistsByID(id)
		if err != nil {
			t.Fatalf("NodeExistsByID(%d) error = %v", id, err)
		}
		if !exists {
			t.Fatalf("expected admin node %d to exist", id)
		}
	}
}

func requireNodeExists(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if !exists {
		t.Fatalf("expected node %q to exist", name)
	}
}

func requireNodeNotExists(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if exists {
		t.Fatalf("expected node %q not to exist", name)
	}
}

var _ bootstrap.PolicyBootstrapper = bootstrapFunc(nil)

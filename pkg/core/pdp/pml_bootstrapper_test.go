package pdp_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/pdp/bootstrap"
)

func TestPMLBootstrapper(t *testing.T) {
	t.Run("test", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

		input := `
set resource access rights ["read", "write"]

create pc "pc1"
create ua "ua1" in ["pc1"]
create oa "oa1" in ["pc1"]

associate "ua1" to "oa1" with ["read"]

assign "u1" to ["ua1"]

op1()

routine1()
`

		op1 := operation.NewAdminOperation("op1", typepkg.VOID_TYPE, nil, nil)
		op1.Operation.WithExecutor(func(pm modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
			_, err := pm.Modify().Graph().CreatePolicyClass("op1")
			return nil, err
		})

		routine1 := operation.Routine{Operation: operation.NewOperation("routine1", typepkg.VOID_TYPE, nil, nil)}
		routine1.Operation.WithExecutor(func(pm modification.PolicyMachine, userCtx policyctx.UserContext, actualArgs arg.Args) (any, error) {
			_, err := pm.Modify().Graph().CreatePolicyClass("routine1")
			return nil, err
		})

		if err := pap.Plugins().AddOperation(op1); err != nil {
			t.Fatalf("AddOperation(op1) error = %v", err)
		}
		if err := pap.Plugins().AddOperation(routine1); err != nil {
			t.Fatalf("AddOperation(routine1) error = %v", err)
		}

		if err := p.Bootstrap(bootstrap.NewPMLBootstrapper("u1", input)); err != nil {
			t.Fatalf("Bootstrap(PMLBootstrapper) error = %v", err)
		}

		requireNodeExists(t, pap, "pc1")
		requireNodeExists(t, pap, "op1")
		requireNodeExists(t, pap, "routine1")
		requireNodeExists(t, pap, "ua1")
		requireNodeExists(t, pap, "oa1")
		requireNodeExists(t, pap, "u1")
	})

	t.Run("testBootstrapThrowsExceptionWhenUserNotAssigned", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		p := pdp.NewPDP(pap)

		err := p.Bootstrap(bootstrap.NewPMLBootstrapper("u1", `create pc "pc1"`))
		if err == nil {
			t.Fatal("Bootstrap(PMLBootstrapper) error = nil, want DisconnectedNodeException")
		}
		if _, ok := err.(*exception.DisconnectedNodeException); !ok {
			t.Fatalf("Bootstrap(PMLBootstrapper) error = %T, want *DisconnectedNodeException", err)
		}
	})
}

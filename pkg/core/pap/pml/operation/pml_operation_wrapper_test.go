package operation_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestPMLOperationWrapperMultipleLayersOfWrappedOperations(t *testing.T) {
	pmlInput := `
adminop op4() string {
   return "op4"
}

create pc op1(a=op2(a=op3(a=op4())))
`

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	a := param.NewFormalParameter("a", typepkg.STRING_TYPE)

	op1 := operation.NewAdminOperation("op1", typepkg.STRING_TYPE, []param.FormalParameter{a}, nil)
	op1.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		return args.Get(a)
	})

	op2 := operation.NewAdminOperation("op2", typepkg.STRING_TYPE, []param.FormalParameter{a}, nil)
	op2.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		return args.Get(a)
	})

	op3 := operation.NewAdminOperation("op3", typepkg.STRING_TYPE, []param.FormalParameter{a}, nil)
	op3.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		return args.Get(a)
	})

	if err := pap.Modify().Operations().CreateOperation(op1); err != nil {
		t.Fatalf("CreateOperation(op1) error = %v", err)
	}
	if err := pap.Modify().Operations().CreateOperation(op2); err != nil {
		t.Fatalf("CreateOperation(op2) error = %v", err)
	}
	if err := pap.Modify().Operations().CreateOperation(op3); err != nil {
		t.Fatalf("CreateOperation(op3) error = %v", err)
	}

	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(1), pmlInput); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	exists, err := pap.Query().Graph().NodeExistsByName("op4")
	if err != nil {
		t.Fatalf("NodeExistsByName(op4) error = %v", err)
	}
	if !exists {
		t.Fatal("NodeExistsByName(op4) = false, want true")
	}
}

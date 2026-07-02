package pml

import (
	"strings"
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

func TestPMLCompilerEventContextParams(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	input := `
@EventCtx(a, b, string c)
resourceop op1(string a, string b)
@EventCtx(a, string c)
resourceop op2(string a, string b)
@EventCtx(a)
resourceop op3(string a, string b)
`

	compiled, err := NewPMLCompiler().CompilePML(pap.PAP, input)
	if err != nil {
		t.Fatalf("CompilePML() error = %v", err)
	}
	if len(compiled) != 3 {
		t.Fatalf("CompilePML() statement count = %d, want 3", len(compiled))
	}

	op1, ok := compiled[0].(statementoperation.ResourceOpDefinitionStatement)
	if !ok {
		t.Fatalf("statement[0] type = %T, want ResourceOpDefinitionStatement", compiled[0])
	}
	signature := op1.GetSignature()
	eventParams := signature.EventParameters()
	if len(eventParams) != 3 {
		t.Fatalf("EventParameters() len = %d, want 3", len(eventParams))
	}
	if eventParams[0].Name() != "a" || eventParams[1].Name() != "b" || eventParams[2].Name() != "c" {
		t.Fatalf("EventParameters() names = %q, %q, %q", eventParams[0].Name(), eventParams[1].Name(), eventParams[2].Name())
	}
}

func TestPMLCompilerRejectsInvalidEventContextParams(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = NewPMLCompiler().CompilePML(pap.PAP, `
@EventCtx(a, b, c)
resourceop op1(string a, string b)
`)
	if err == nil {
		t.Fatal("CompilePML() error = nil, want invalid event arg error")
	}
	if !strings.Contains(err.Error(), "event arg 'c' has no type and does not match any formal parameter") {
		t.Fatalf("CompilePML() error = %v, want missing event type message", err)
	}

	_, err = NewPMLCompiler().CompilePML(pap.PAP, `
@EventCtx(a, string b)
resourceop op1(string a, string b)
`)
	if err == nil {
		t.Fatal("CompilePML() error = nil, want event/formal conflict error")
	}
	if !strings.Contains(err.Error(), "event arg already defined as formal parameter 'b'") {
		t.Fatalf("CompilePML() error = %v, want event/formal conflict message", err)
	}
}

func TestPMLRequiredCapabilityFuncCanExecute(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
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
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u2", []int64{ua2}); err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String())); err != nil {
		t.Fatalf("Associate() error = %v", err)
	}

	compiled, err := NewPMLCompiler().CompilePML(pap.PAP, `
@ReqCap({
    if true {
        require ["admin:graph:assignment:ascendant:create"] on [PM_ADMIN_BASE_OA]
    }
})
adminop op1() {
}
`)
	if err != nil {
		t.Fatalf("CompilePML() error = %v", err)
	}
	if len(compiled) != 1 {
		t.Fatalf("CompilePML() statement count = %d, want 1", len(compiled))
	}

	execCtx, err := pmlcontext.NewExecutionContext(nil, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	if _, err := compiled[0].Execute(execCtx, pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	opAny, err := pap.Query().Operations().GetOperation("op1")
	if err != nil {
		t.Fatalf("GetOperation() error = %v", err)
	}
	op, ok := opAny.(papop.Op)
	if !ok {
		t.Fatalf("operation type = %T, want operation.Op", opAny)
	}
	if err := op.CanExecute(pap.PAP, policyctx.UserNodeByName("u1"), arg.NewArgs()); err != nil {
		t.Fatalf("CanExecute(u1) error = %v", err)
	}
	if err := op.CanExecute(pap.PAP, policyctx.UserNodeByName("u2"), arg.NewArgs()); err == nil {
		t.Fatal("CanExecute(u2) error = nil, want unauthorized")
	} else if _, ok := err.(*pdpunauth.UnauthorizedException); !ok {
		t.Fatalf("CanExecute(u2) error = %T, want *UnauthorizedException", err)
	}
}

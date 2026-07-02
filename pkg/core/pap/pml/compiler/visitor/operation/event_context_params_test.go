package operation_test

import (
	"testing"

	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestEventContextParamsOK(t *testing.T) {
	input := `
@EventCtx(a, b, string c)
resourceop op1(string a, string b)
@EventCtx(a, string c)
resourceop op2(string a, string b)
@EventCtx(a)
resourceop op3(string a, string b)
`

	testPAP, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}

	if _, err := pml.Execute(testPAP.PAP, nil, input); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	opAny, err := testPAP.Query().Operations().GetOperation("op1")
	if err != nil {
		t.Fatalf("GetOperation(op1) error = %v", err)
	}
	op, ok := opAny.(coreop.Op)
	if !ok {
		t.Fatalf("operation type = %T, want operation.Op", opAny)
	}
	actual := op.GetEventParameters()
	if len(actual) != 3 {
		t.Fatalf("event parameter count = %d, want 3", len(actual))
	}
	assertFormalParameterPresent(t, actual, param.NewFormalParameter("a", typepkg.STRING_TYPE))
	assertFormalParameterPresent(t, actual, param.NewFormalParameter("b", typepkg.STRING_TYPE))
	assertFormalParameterPresent(t, actual, param.NewFormalParameter("c", typepkg.STRING_TYPE))
}

func TestEventContextParamsWhenEventParamDoesNotHaveTypeAndIsNotFormalParamThrowsException(t *testing.T) {
	input := `
@EventCtx(a, b, c)
resourceop op1(string a, string b)
`

	testPAP, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}

	_, err = pml.Execute(testPAP.PAP, nil, input)
	if err == nil {
		t.Fatal("Execute() error = nil, want PMLCompilationException")
	}
	compilationErr, ok := err.(*pmlexception.PMLCompilationException)
	if !ok {
		t.Fatalf("Execute() error = %T, want *PMLCompilationException", err)
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "event arg 'c' has no type and does not match any formal parameter" {
		t.Fatalf("first error = %q, want %q", got, "event arg 'c' has no type and does not match any formal parameter")
	}
}

func TestEventContextParamsWhenEventParamClashesWithFormalParamThrowsException(t *testing.T) {
	input := `
@EventCtx(a, string b)
resourceop op1(string a, string b)
`

	testPAP, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}

	_, err = pml.Execute(testPAP.PAP, nil, input)
	if err == nil {
		t.Fatal("Execute() error = nil, want PMLCompilationException")
	}
	compilationErr, ok := err.(*pmlexception.PMLCompilationException)
	if !ok {
		t.Fatalf("Execute() error = %T, want *PMLCompilationException", err)
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "event arg already defined as formal parameter 'b'" {
		t.Fatalf("first error = %q, want %q", got, "event arg already defined as formal parameter 'b'")
	}
}

func assertFormalParameterPresent(t *testing.T, actual []param.FormalParameter, want param.FormalParameter) {
	t.Helper()

	for _, candidate := range actual {
		if candidate.Name() == want.Name() && candidate.Type().Name() == want.Type().Name() && candidate.Required() == want.Required() {
			return
		}
	}

	t.Fatalf("formal parameter %+v not found in %#v", want, actual)
}

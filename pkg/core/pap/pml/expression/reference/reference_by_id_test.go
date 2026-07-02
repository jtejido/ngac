package reference_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestReferenceByIDGetType(t *testing.T) {
	expr := reference.NewVariableReferenceExpression("a", typepkg.STRING_TYPE)

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	visitorContext := pmlcontext.NewVisitorContext(compileScope)
	if err := visitorContext.Scope().AddVariable("a", compiler.NewVariable("a", typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(a) error = %v", err)
	}

	if !expr.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("Type() = %s, want %s", expr.Type().Name(), typepkg.STRING_TYPE.Name())
	}
}

func TestReferenceByIDExecute(t *testing.T) {
	expr := reference.NewVariableReferenceExpression("a", typepkg.STRING_TYPE)

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	executionContext, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByID(0), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}

	expected := "test"
	if err := executionContext.Scope().AddVariable("a", expected); err != nil {
		t.Fatalf("AddVariable(a) error = %v", err)
	}

	actual, err := expr.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if actual != expected {
		t.Fatalf("Execute() = %#v, want %#v", actual, expected)
	}
}

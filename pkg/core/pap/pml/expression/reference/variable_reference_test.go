package reference_test

import (
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlctx "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestVariableReferenceExpression(t *testing.T) {
	pap := newReferenceTestPAP(t)
	ctx, err := pmlctx.NewExecutionContext(nil, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	if err := ctx.Scope().AddVariable("a", "value"); err != nil {
		t.Fatalf("AddVariable() error = %v", err)
	}

	expr := reference.NewVariableReferenceExpression("a", typepkg.STRING_TYPE)
	got, err := expr.Execute(ctx, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got != "value" {
		t.Fatalf("Execute() = %#v, want %q", got, "value")
	}
}

func newReferenceTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

package literal_test

import (
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlctx "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestStringLiteralExpression(t *testing.T) {
	pap := newLiteralTestPAP(t)
	ctx, err := pmlctx.NewExecutionContext(nil, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}

	expr := literal.NewStringLiteralExpression("test")
	if expr.Type().Name() != typepkg.STRING_TYPE.Name() {
		t.Fatalf("Type() = %q, want %q", expr.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	got, err := expr.Execute(ctx, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got != "test" {
		t.Fatalf("Execute() = %#v, want %q", got, "test")
	}
	if expr.String() != "\"test\"" {
		t.Fatalf("String() = %q, want %q", expr.String(), "\"test\"")
	}
}

func newLiteralTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

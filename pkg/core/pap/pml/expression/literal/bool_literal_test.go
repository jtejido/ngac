package literal_test

import (
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlctx "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
)

func TestBoolLiteralExpression(t *testing.T) {
	pap := newLiteralTestPAP(t)
	ctx, err := pmlctx.NewExecutionContext(nil, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}

	expr := literal.NewBoolLiteralExpression(true)
	if expr.Type().Name() != typepkg.BOOLEAN_TYPE.Name() {
		t.Fatalf("Type() = %q, want %q", expr.Type().Name(), typepkg.BOOLEAN_TYPE.Name())
	}
	got, err := expr.Execute(ctx, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got != true {
		t.Fatalf("Execute() = %#v, want %v", got, true)
	}
}

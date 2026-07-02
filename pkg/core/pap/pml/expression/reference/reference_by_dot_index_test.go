package reference_test

import (
	"reflect"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlctx "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
)

func TestDotIndexExpression(t *testing.T) {
	pap := newReferenceTestPAP(t)
	ctx, err := pmlctx.NewExecutionContext(nil, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	if err := ctx.Scope().AddVariable("a", map[string]any{"b": []string{"1", "2"}}); err != nil {
		t.Fatalf("AddVariable() error = %v", err)
	}

	expr := reference.NewDotIndexExpression(
		reference.NewVariableReferenceExpression("a", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ListOf(typepkg.STRING_TYPE))),
		"b",
		typepkg.ListOf(typepkg.STRING_TYPE),
	)
	got, err := expr.Execute(ctx, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	want := []string{"1", "2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Execute() = %#v, want %#v", got, want)
	}
}

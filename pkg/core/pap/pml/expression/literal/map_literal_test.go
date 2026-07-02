package literal_test

import (
	"reflect"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlctx "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
)

func TestMapLiteralExpression(t *testing.T) {
	pap := newLiteralTestPAP(t)
	ctx, err := pmlctx.NewExecutionContext(nil, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}

	expr := literal.NewMapLiteralExpression(
		map[expression.Expression]expression.Expression{
			literal.NewStringLiteralExpression("a"): literal.NewStringLiteralExpression("1"),
			literal.NewStringLiteralExpression("b"): literal.NewStringLiteralExpression("2"),
		},
		typepkg.STRING_TYPE,
		typepkg.STRING_TYPE,
	)

	got, err := expr.Execute(ctx, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	want := map[string]string{"a": "1", "b": "2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Execute() = %#v, want %#v", got, want)
	}
}

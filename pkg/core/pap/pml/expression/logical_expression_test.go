package expression_test

import (
	"reflect"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
)

func TestLogicalExpressionCompile(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `true && false`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	logicalExpression, ok := actual.(expression.LogicalExpression)
	if !ok {
		t.Fatalf("expression type = %T, want LogicalExpression", actual)
	}
	want := expression.NewLogicalExpression(
		literal.NewBoolLiteralExpression(true),
		literal.NewBoolLiteralExpression(false),
		true,
	)
	if !reflect.DeepEqual(want, logicalExpression) {
		t.Fatalf("expression = %#v, want %#v", logicalExpression, want)
	}
}

func TestLogicalExpressionExecute(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `true && false`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	value := executeExpression(t, actual)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}

	actual, visitorCtx = compileExpressionExpected(t, `false || true`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	value = executeExpression(t, actual)
	if value != true {
		t.Fatalf("Execute() = %#v, want %v", value, true)
	}
}

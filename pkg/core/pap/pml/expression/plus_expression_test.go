package expression_test

import (
	"reflect"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
)

func TestPlus(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `"a" + "b"`, typepkg.STRING_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	plusExpression, ok := actual.(expression.PlusExpression)
	if !ok {
		t.Fatalf("expression type = %T, want PlusExpression", actual)
	}
	want := expression.NewPlusExpression(
		literal.NewStringLiteralExpression("a"),
		literal.NewStringLiteralExpression("b"),
	)
	if !reflect.DeepEqual(want, plusExpression) {
		t.Fatalf("expression = %#v, want %#v", plusExpression, want)
	}

	value := executeExpression(t, plusExpression)
	if value != "ab" {
		t.Fatalf("Execute() = %#v, want %q", value, "ab")
	}
}

func TestPlus3Expressions(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `"a" + "b" + "c"`, typepkg.STRING_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	plusExpression, ok := actual.(expression.PlusExpression)
	if !ok {
		t.Fatalf("expression type = %T, want PlusExpression", actual)
	}
	want := expression.NewPlusExpression(
		expression.NewPlusExpression(
			literal.NewStringLiteralExpression("a"),
			literal.NewStringLiteralExpression("b"),
		),
		literal.NewStringLiteralExpression("c"),
	)
	if !reflect.DeepEqual(want, plusExpression) {
		t.Fatalf("expression = %#v, want %#v", plusExpression, want)
	}

	value := executeExpression(t, plusExpression)
	if value != "abc" {
		t.Fatalf("Execute() = %#v, want %q", value, "abc")
	}
}

func TestPlusNonStringType(t *testing.T) {
	visitorCtx := newExpressionVisitorContext(t)
	ctx := parseExpression(t, `"a" + "b" + ["c"]`)
	_, err := visitorpkg.CompileExpressionExpected(visitorCtx, ctx, typepkg.STRING_TYPE)
	if err == nil {
		t.Fatal("CompileExpressionExpected() error = nil, want PMLCompilationRuntimeException")
	}
	compilationErr, ok := err.(*pmlexception.PMLCompilationRuntimeException)
	if !ok {
		t.Fatalf("CompileExpressionExpected() error = %T, want *PMLCompilationRuntimeException", err)
	}
	if len(compilationErr.Errors()) != 1 {
		t.Fatalf("error count = %d, want 1", len(compilationErr.Errors()))
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "expected expression type string, got []string" {
		t.Fatalf("first error = %q, want %q", got, "expected expression type string, got []string")
	}
}

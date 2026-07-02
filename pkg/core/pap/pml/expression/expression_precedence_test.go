package expression_test

import (
	"reflect"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	referenceexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
)

func TestExpressionPrecedenceDotIndexHigherThanNegate(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addBoolMapVar(t, visitorCtx, "a")

	result := compileAnyExpression(t, visitorCtx, `!a.b`)

	_, ok := result.(expression.NegatedExpression)
	if !ok {
		t.Fatalf("expression type = %T, want NegatedExpression", result)
	}
	want := expression.NewNegatedExpression(
		referenceexpr.NewDotIndexExpression(
			referenceexpr.NewVariableReferenceExpression("a", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.BOOLEAN_TYPE)),
			"b",
			typepkg.BOOLEAN_TYPE,
		),
	)
	if !reflect.DeepEqual(want, result) {
		t.Fatalf("expression = %#v, want %#v", result, want)
	}
}

func TestExpressionPrecedenceBracketIndexHigherThanNegate(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addBoolMapVar(t, visitorCtx, "a")

	result := compileAnyExpression(t, visitorCtx, `!a["k"]`)

	_, ok := result.(expression.NegatedExpression)
	if !ok {
		t.Fatalf("expression type = %T, want NegatedExpression", result)
	}
	want := expression.NewNegatedExpression(
		referenceexpr.NewBracketIndexExpression(
			referenceexpr.NewVariableReferenceExpression("a", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.BOOLEAN_TYPE)),
			stringLiteral("k"),
			typepkg.BOOLEAN_TYPE,
		),
	)
	if !reflect.DeepEqual(want, result) {
		t.Fatalf("expression = %#v, want %#v", result, want)
	}
}

func TestExpressionPrecedenceNegateHigherThanLogicalAnd(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addBoolVar(t, visitorCtx, "a")
	addBoolVar(t, visitorCtx, "b")

	result := compileAnyExpression(t, visitorCtx, `!a && b`)

	_, ok := result.(expression.LogicalExpression)
	if !ok {
		t.Fatalf("expression type = %T, want LogicalExpression", result)
	}
	want := expression.NewLogicalExpression(
		expression.NewNegatedExpression(referenceexpr.NewVariableReferenceExpression("a", typepkg.BOOLEAN_TYPE)),
		referenceexpr.NewVariableReferenceExpression("b", typepkg.BOOLEAN_TYPE),
		true,
	)
	if !reflect.DeepEqual(want, result) {
		t.Fatalf("expression = %#v, want %#v", result, want)
	}
}

func TestExpressionPrecedenceNegateHigherThanLogicalOr(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addBoolVar(t, visitorCtx, "a")
	addBoolVar(t, visitorCtx, "b")

	result := compileAnyExpression(t, visitorCtx, `!a || b`)

	_, ok := result.(expression.LogicalExpression)
	if !ok {
		t.Fatalf("expression type = %T, want LogicalExpression", result)
	}
	want := expression.NewLogicalExpression(
		expression.NewNegatedExpression(referenceexpr.NewVariableReferenceExpression("a", typepkg.BOOLEAN_TYPE)),
		referenceexpr.NewVariableReferenceExpression("b", typepkg.BOOLEAN_TYPE),
		false,
	)
	if !reflect.DeepEqual(want, result) {
		t.Fatalf("expression = %#v, want %#v", result, want)
	}
}

func TestExpressionPrecedenceLogicalAndHigherThanLogicalOr(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addBoolVar(t, visitorCtx, "a")
	addBoolVar(t, visitorCtx, "b")
	addBoolVar(t, visitorCtx, "c")

	result := compileAnyExpression(t, visitorCtx, `a || b && c`)

	want := expression.NewLogicalExpression(
		referenceexpr.NewVariableReferenceExpression("a", typepkg.BOOLEAN_TYPE),
		expression.NewLogicalExpression(
			referenceexpr.NewVariableReferenceExpression("b", typepkg.BOOLEAN_TYPE),
			referenceexpr.NewVariableReferenceExpression("c", typepkg.BOOLEAN_TYPE),
			true,
		),
		false,
	)
	if !reflect.DeepEqual(want, result) {
		t.Fatalf("expression = %#v, want %#v", result, want)
	}
}

func TestExpressionPrecedenceEqualsHigherThanLogicalAnd(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addBoolVar(t, visitorCtx, "a")
	addStringVar(t, visitorCtx, "b")
	addStringVar(t, visitorCtx, "c")

	result := compileAnyExpression(t, visitorCtx, `a && b == c`)

	want := expression.NewLogicalExpression(
		referenceexpr.NewVariableReferenceExpression("a", typepkg.BOOLEAN_TYPE),
		expression.NewEqualsExpression(
			referenceexpr.NewVariableReferenceExpression("b", typepkg.STRING_TYPE),
			referenceexpr.NewVariableReferenceExpression("c", typepkg.STRING_TYPE),
			true,
		),
		true,
	)
	if !reflect.DeepEqual(want, result) {
		t.Fatalf("expression = %#v, want %#v", result, want)
	}
}

func TestExpressionPrecedencePlusHigherThanEquals(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addStringVar(t, visitorCtx, "a")
	addStringVar(t, visitorCtx, "b")
	addStringVar(t, visitorCtx, "c")

	result := compileAnyExpression(t, visitorCtx, `a == b + c`)

	want := expression.NewEqualsExpression(
		referenceexpr.NewVariableReferenceExpression("a", typepkg.STRING_TYPE),
		expression.NewPlusExpression(
			referenceexpr.NewVariableReferenceExpression("b", typepkg.STRING_TYPE),
			referenceexpr.NewVariableReferenceExpression("c", typepkg.STRING_TYPE),
		),
		true,
	)
	if !reflect.DeepEqual(want, result) {
		t.Fatalf("expression = %#v, want %#v", result, want)
	}
}

func TestExpressionPrecedenceIndexHigherThanPlus(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addStringMapVar(t, visitorCtx, "a")
	addStringMapVar(t, visitorCtx, "b")

	result := compileAnyExpression(t, visitorCtx, `a.x + b.y`)

	plusExpr, ok := result.(expression.PlusExpression)
	if !ok {
		t.Fatalf("expression type = %T, want PlusExpression", result)
	}
	if plusExpr.String() != "a.x + b.y" {
		t.Fatalf("expression string = %q, want %q", plusExpr.String(), "a.x + b.y")
	}
	if plusExpr.Type().Name() != typepkg.STRING_TYPE.Name() {
		t.Fatalf("expression type = %s, want %s", plusExpr.Type().Name(), typepkg.STRING_TYPE.Name())
	}
}

func TestExpressionPrecedenceFullPrecedenceChain(t *testing.T) {
	visitorCtx := newPrecedenceVisitorContext(t)
	addBoolVar(t, visitorCtx, "a")
	addBoolVar(t, visitorCtx, "b")
	addStringVar(t, visitorCtx, "c")
	addStringVar(t, visitorCtx, "d")
	addStringVar(t, visitorCtx, "e")

	result := compileAnyExpression(t, visitorCtx, `a || b && c == d + e`)

	want := expression.NewLogicalExpression(
		referenceexpr.NewVariableReferenceExpression("a", typepkg.BOOLEAN_TYPE),
		expression.NewLogicalExpression(
			referenceexpr.NewVariableReferenceExpression("b", typepkg.BOOLEAN_TYPE),
			expression.NewEqualsExpression(
				referenceexpr.NewVariableReferenceExpression("c", typepkg.STRING_TYPE),
				expression.NewPlusExpression(
					referenceexpr.NewVariableReferenceExpression("d", typepkg.STRING_TYPE),
					referenceexpr.NewVariableReferenceExpression("e", typepkg.STRING_TYPE),
				),
				true,
			),
			true,
		),
		false,
	)
	if !reflect.DeepEqual(want, result) {
		t.Fatalf("expression = %#v, want %#v", result, want)
	}
}

func newPrecedenceVisitorContext(t *testing.T) *pmlcontext.VisitorContext {
	return newExpressionVisitorContext(t)
}

func addBoolVar(t *testing.T, visitorCtx *pmlcontext.VisitorContext, name string) {
	t.Helper()
	if err := visitorCtx.Scope().AddVariable(name, compiler.NewVariable(name, typepkg.BOOLEAN_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(%s) error = %v", name, err)
	}
}

func addStringVar(t *testing.T, visitorCtx *pmlcontext.VisitorContext, name string) {
	t.Helper()
	if err := visitorCtx.Scope().AddVariable(name, compiler.NewVariable(name, typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(%s) error = %v", name, err)
	}
}

func addBoolMapVar(t *testing.T, visitorCtx *pmlcontext.VisitorContext, name string) {
	t.Helper()
	if err := visitorCtx.Scope().AddVariable(name, compiler.NewVariable(name, typepkg.MapOf(typepkg.STRING_TYPE, typepkg.BOOLEAN_TYPE), false)); err != nil {
		t.Fatalf("AddVariable(%s) error = %v", name, err)
	}
}

func addStringMapVar(t *testing.T, visitorCtx *pmlcontext.VisitorContext, name string) {
	t.Helper()
	if err := visitorCtx.Scope().AddVariable(name, compiler.NewVariable(name, typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE), false)); err != nil {
		t.Fatalf("AddVariable(%s) error = %v", name, err)
	}
}

func compileAnyExpression(t *testing.T, visitorCtx *pmlcontext.VisitorContext, input string) expression.Expression {
	t.Helper()
	actual, err := compileAnyExpressionWithContext(visitorCtx, input)
	if err != nil {
		t.Fatalf("compileAnyExpressionWithContext(%q) error = %v", input, err)
	}
	return actual
}

func compileAnyExpressionWithContext(visitorCtx *pmlcontext.VisitorContext, input string) (expression.Expression, error) {
	return compileExpressionWithContext(visitorCtx, input, typepkg.ANY_TYPE)
}

func stringLiteral(v string) expression.Expression {
	return literal.NewStringLiteralExpression(v)
}

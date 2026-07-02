package expression_test

import (
	"reflect"
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
)

func TestEqualsString(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `"a" == "a"`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression, ok := actual.(expression.EqualsExpression)
	if !ok {
		t.Fatalf("expression type = %T, want EqualsExpression", actual)
	}
	want := expression.NewEqualsExpression(
		literal.NewStringLiteralExpression("a"),
		literal.NewStringLiteralExpression("a"),
		true,
	)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}

	value := executeExpression(t, equalsExpression)
	if value != true {
		t.Fatalf("Execute() = %#v, want %v", value, true)
	}
}

func TestNotEqualsString(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `"a" != "a"`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression, ok := actual.(expression.EqualsExpression)
	if !ok {
		t.Fatalf("expression type = %T, want EqualsExpression", actual)
	}
	want := expression.NewEqualsExpression(
		literal.NewStringLiteralExpression("a"),
		literal.NewStringLiteralExpression("a"),
		false,
	)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}

	value := executeExpression(t, equalsExpression)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

func TestEqualsArray(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `["a", "b"] == ["a", "b"]`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression := actual.(expression.EqualsExpression)
	want := expression.NewEqualsExpression(buildArrayLiteral("a", "b"), buildArrayLiteral("a", "b"), true)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value := executeExpression(t, equalsExpression)
	if value != true {
		t.Fatalf("Execute() = %#v, want %v", value, true)
	}

	actual, visitorCtx = compileExpressionExpected(t, `["a", "b"] == ["b", "a"]`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression = actual.(expression.EqualsExpression)
	want = expression.NewEqualsExpression(buildArrayLiteral("a", "b"), buildArrayLiteral("b", "a"), true)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value = executeExpression(t, equalsExpression)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

func TestNotEqualsArray(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `["a", "b"] != ["a", "b"]`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression := actual.(expression.EqualsExpression)
	want := expression.NewEqualsExpression(buildArrayLiteral("a", "b"), buildArrayLiteral("a", "b"), false)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value := executeExpression(t, equalsExpression)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

func TestEqualsBool(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `true == true`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression := actual.(expression.EqualsExpression)
	want := expression.NewEqualsExpression(
		literal.NewBoolLiteralExpression(true),
		literal.NewBoolLiteralExpression(true),
		true,
	)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value := executeExpression(t, equalsExpression)
	if value != true {
		t.Fatalf("Execute() = %#v, want %v", value, true)
	}

	actual, visitorCtx = compileExpressionExpected(t, `true == false`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression = actual.(expression.EqualsExpression)
	want = expression.NewEqualsExpression(
		literal.NewBoolLiteralExpression(true),
		literal.NewBoolLiteralExpression(false),
		true,
	)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value = executeExpression(t, equalsExpression)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

func TestNotEqualsBool(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `true != true`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression := actual.(expression.EqualsExpression)
	want := expression.NewEqualsExpression(
		literal.NewBoolLiteralExpression(true),
		literal.NewBoolLiteralExpression(true),
		false,
	)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value := executeExpression(t, equalsExpression)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

func TestEqualsMap(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `{"a": "a", "b": "b"} == {"a": "a", "b": "b"}`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression := actual.(expression.EqualsExpression)
	want := expression.NewEqualsExpression(buildMapLiteral("a", "a", "b", "b"), buildMapLiteral("a", "a", "b", "b"), true)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value := executeExpression(t, equalsExpression)
	if value != true {
		t.Fatalf("Execute() = %#v, want %v", value, true)
	}

	actual, visitorCtx = compileExpressionExpected(t, `{"a": "a", "b": "b"} == {"a": "a", "b": "c"}`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression = actual.(expression.EqualsExpression)
	want = expression.NewEqualsExpression(buildMapLiteral("a", "a", "b", "b"), buildMapLiteral("a", "a", "b", "c"), true)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value = executeExpression(t, equalsExpression)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

func TestNotEqualsMap(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `{"a": "a", "b": "b"} != {"a": "a", "b": "b"}`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	equalsExpression := actual.(expression.EqualsExpression)
	want := expression.NewEqualsExpression(buildMapLiteral("a", "a", "b", "b"), buildMapLiteral("a", "a", "b", "b"), false)
	if !reflect.DeepEqual(want, equalsExpression) {
		t.Fatalf("expression = %#v, want %#v", equalsExpression, want)
	}
	value := executeExpression(t, equalsExpression)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

func TestEqualsWithParens(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `("a" + "b") == "ab"`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	value := executeExpression(t, actual)
	if value != true {
		t.Fatalf("Execute() = %#v, want %v", value, true)
	}
}

func TestNotEqualsDifferentTypes(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `"a" != true`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	value := executeExpression(t, actual)
	if value != true {
		t.Fatalf("Execute() = %#v, want %v", value, true)
	}
}

func compileExpressionExpected(t *testing.T, input string, expectedType typepkg.Type) (expression.Expression, *pmlcontext.VisitorContext) {
	t.Helper()

	visitorCtx := newExpressionVisitorContext(t)
	ctx := parseExpression(t, input)
	actual, err := visitorpkg.CompileExpressionExpected(visitorCtx, ctx, expectedType)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(%q) error = %v", input, err)
	}
	return actual, visitorCtx
}

func compileExpression(t *testing.T, input string) (expression.Expression, *pmlcontext.VisitorContext) {
	t.Helper()

	visitorCtx := newExpressionVisitorContext(t)
	ctx := parseExpression(t, input)
	actual, err := visitorpkg.CompileExpression(visitorCtx, ctx)
	if err != nil {
		t.Fatalf("CompileExpression(%q) error = %v", input, err)
	}
	return actual, visitorCtx
}

func newExpressionVisitorContext(t *testing.T) *pmlcontext.VisitorContext {
	t.Helper()

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	return pmlcontext.NewVisitorContext(compileScope)
}

func parseExpression(t *testing.T, input string) pmlantlr.IExpressionContext {
	t.Helper()

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	return parser.Expression()
}

func executeExpression(t *testing.T, expr expression.Expression) any {
	t.Helper()

	pap := newExpressionTestPAP(t)
	ctx, err := pmlcontext.NewExecutionContext(nil, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	got, err := expr.Execute(ctx, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	return got
}

func buildArrayLiteral(values ...string) literal.ArrayLiteralExpression {
	compiled := make([]expression.Expression, 0, len(values))
	for _, value := range values {
		compiled = append(compiled, literal.NewStringLiteralExpression(value))
	}
	return literal.NewArrayLiteralExpression(compiled, typepkg.STRING_TYPE)
}

func buildMapLiteral(kv ...string) literal.MapLiteralExpression {
	compiled := map[expression.Expression]expression.Expression{}
	for i := 0; i < len(kv); i += 2 {
		compiled[literal.NewStringLiteralExpression(kv[i])] = literal.NewStringLiteralExpression(kv[i+1])
	}
	return literal.NewMapLiteralExpression(compiled, typepkg.STRING_TYPE, typepkg.STRING_TYPE)
}

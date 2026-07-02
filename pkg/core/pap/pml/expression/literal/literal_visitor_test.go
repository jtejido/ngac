package literal_test

import (
	"reflect"
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
)

func TestLiteralVisitorVisitStringLiteralExpression(t *testing.T) {
	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `"test"`), typepkg.STRING_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	want := literal.NewStringLiteralExpression("test")
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("literal = %#v, want %#v", actual, want)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
}

func TestLiteralVisitorVisitBoolLiteral(t *testing.T) {
	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `true`), typepkg.BOOLEAN_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	want := literal.NewBoolLiteralExpression(true)
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("literal = %#v, want %#v", actual, want)
	}
	if !actual.Type().Equals(typepkg.BOOLEAN_TYPE) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.BOOLEAN_TYPE.Name())
	}
}

func TestLiteralVisitorVisitArrayLiteral(t *testing.T) {
	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `["a", ["b"]]`), typepkg.ListOf(typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	want := literal.NewArrayLiteralExpression(
		[]expression.Expression{
			literal.NewStringLiteralExpression("a"),
			literal.NewArrayLiteralExpression([]expression.Expression{
				literal.NewStringLiteralExpression("b"),
			}, typepkg.STRING_TYPE),
		},
		typepkg.ANY_TYPE,
	)
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("literal = %#v, want %#v", actual, want)
	}
	if !actual.Type().Equals(typepkg.ListOf(typepkg.ANY_TYPE)) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.ListOf(typepkg.ANY_TYPE).Name())
	}

	visitorContext = newLiteralVisitorContext(t)
	actual, err = visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `["a", "b"]`), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	want = buildArrayLiteral("a", "b")
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("literal = %#v, want %#v", actual, want)
	}
	if !actual.Type().Equals(typepkg.ListOf(typepkg.STRING_TYPE)) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.ListOf(typepkg.STRING_TYPE).Name())
	}
}

func TestLiteralVisitorVisitArrayLiteralScopeException(t *testing.T) {
	visitorContext := newLiteralVisitorContext(t)
	_, err := visitorpkg.CompileExpression(visitorContext, parseLiteralExpression(t, `["a", b]`))
	if err == nil {
		t.Fatal("CompileExpression() error = nil, want PMLCompilationRuntimeException")
	}
	compilationErr, ok := err.(*pmlexception.PMLCompilationRuntimeException)
	if !ok {
		t.Fatalf("error type = %T, want *PMLCompilationRuntimeException", err)
	}
	if len(compilationErr.Errors()) != 1 {
		t.Fatalf("error count = %d, want 1", len(compilationErr.Errors()))
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "unknown variable 'b' in scope" {
		t.Fatalf("first error = %q, want %q", got, "unknown variable 'b' in scope")
	}
}

func TestLiteralVisitorVisitMapLiteralExpression(t *testing.T) {
	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `{"a": "a1", "b": "b1"}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	want := buildMapLiteral("a", "a1", "b", "b1")
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("literal = %#v, want %#v", actual, want)
	}
	if !actual.Type().Equals(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE)) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE).Name())
	}
}

func TestLiteralVisitorVisitMapLiteralExpressionDifferentValueTypes(t *testing.T) {
	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpression(visitorContext, parseLiteralExpression(t, `{"a": "a1", "b": ["b1"]}`))
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	want := literal.NewMapLiteralExpression(
		map[expression.Expression]expression.Expression{
			literal.NewStringLiteralExpression("a"): literal.NewStringLiteralExpression("a1"),
			literal.NewStringLiteralExpression("b"): literal.NewArrayLiteralExpression(
				[]expression.Expression{literal.NewStringLiteralExpression("b1")},
				typepkg.STRING_TYPE,
			),
		},
		typepkg.STRING_TYPE,
		typepkg.ANY_TYPE,
	)
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("literal = %#v, want %#v", actual, want)
	}
	if !actual.Type().Equals(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE)) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE).Name())
	}
}

func TestLiteralVisitorVisitMapLiteralExpressionDifferentKeyTypes(t *testing.T) {
	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `{"a": "a1", ["b"]: "b1"}`), typepkg.MapOf(typepkg.ANY_TYPE, typepkg.STRING_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	want := literal.NewMapLiteralExpressionFromEntries(
		[]literal.MapLiteralEntry{
			literal.NewMapLiteralEntry(literal.NewStringLiteralExpression("a"), literal.NewStringLiteralExpression("a1")),
			literal.NewMapLiteralEntry(
				literal.NewArrayLiteralExpression(
					[]expression.Expression{literal.NewStringLiteralExpression("b")},
					typepkg.STRING_TYPE,
				),
				literal.NewStringLiteralExpression("b1"),
			),
		},
		typepkg.ANY_TYPE,
		typepkg.STRING_TYPE,
	)
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("literal = %#v, want %#v", actual, want)
	}
	if !actual.Type().Equals(typepkg.MapOf(typepkg.ANY_TYPE, typepkg.STRING_TYPE)) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.MapOf(typepkg.ANY_TYPE, typepkg.STRING_TYPE).Name())
	}
}

func TestLiteralVisitorEmptyLiterals(t *testing.T) {
	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpression(visitorContext, parseLiteralExpression(t, `""`))
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if !reflect.DeepEqual(literal.NewStringLiteralExpression(""), actual) {
		t.Fatalf("literal = %#v, want empty string literal", actual)
	}

	visitorContext = newLiteralVisitorContext(t)
	actual, err = visitorpkg.CompileExpression(visitorContext, parseLiteralExpression(t, `[]`))
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if !reflect.DeepEqual(literal.NewArrayLiteralExpression([]expression.Expression{}, typepkg.ANY_TYPE), actual) {
		t.Fatalf("literal = %#v, want empty array literal", actual)
	}

	visitorContext = newLiteralVisitorContext(t)
	actual, err = visitorpkg.CompileExpression(visitorContext, parseLiteralExpression(t, `{}`))
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if !reflect.DeepEqual(literal.NewMapLiteralExpressionFromEntries([]literal.MapLiteralEntry{}, typepkg.ANY_TYPE, typepkg.ANY_TYPE), actual) {
		t.Fatalf("literal = %#v, want empty map literal", actual)
	}
}

func newLiteralVisitorContext(t *testing.T) *pmlcontext.VisitorContext {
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

func parseLiteralExpression(t *testing.T, input string) pmlantlr.IExpressionContext {
	t.Helper()

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	return parser.Expression()
}

func buildArrayLiteral(values ...string) literal.ArrayLiteralExpression {
	compiled := make([]expression.Expression, 0, len(values))
	for _, value := range values {
		compiled = append(compiled, literal.NewStringLiteralExpression(value))
	}
	return literal.NewArrayLiteralExpression(compiled, typepkg.STRING_TYPE)
}

func buildMapLiteral(kv ...string) literal.MapLiteralExpression {
	compiled := make(map[expression.Expression]expression.Expression, len(kv)/2)
	for i := 0; i+1 < len(kv); i += 2 {
		compiled[literal.NewStringLiteralExpression(kv[i])] = literal.NewStringLiteralExpression(kv[i+1])
	}
	return literal.NewMapLiteralExpression(compiled, typepkg.STRING_TYPE, typepkg.STRING_TYPE)
}

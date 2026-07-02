package visitor

import (
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	referenceexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
)

func TestExpressionVisitorCompileWithObjectAsExpectedReturnType(t *testing.T) {
	ctx := parseExpression(t, `
"test"
`)

	actual, err := CompileExpressionExpected(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx, typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(literalexpr.StringLiteralExpression); !ok {
		t.Fatalf("expr type = %T, want StringLiteralExpression", actual)
	}
}

func TestExpressionVisitorCompileWithNoDefinedExpectedType(t *testing.T) {
	ctx := parseExpression(t, `
"test"
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(literalexpr.StringLiteralExpression); !ok {
		t.Fatalf("expr type = %T, want StringLiteralExpression", actual)
	}
}

func TestExpressionVisitorIndexExpressionOnMapLiteral(t *testing.T) {
	ctx := parseExpression(t, `
{"name": "test"}.name
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(referenceexpr.DotIndexExpression); !ok {
		t.Fatalf("expr type = %T, want DotIndexExpression", actual)
	}
}

func TestExpressionVisitorBracketIndexExpressionOnMapLiteral(t *testing.T) {
	ctx := parseExpression(t, `
{"name": "test"}["name"]
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(referenceexpr.BracketIndexExpression); !ok {
		t.Fatalf("expr type = %T, want BracketIndexExpression", actual)
	}
}

func TestExpressionVisitorChainedDotIndexExpression(t *testing.T) {
	ctx := parseExpression(t, `
{"outer": {"inner": "value"}}.outer.inner
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(referenceexpr.DotIndexExpression); !ok {
		t.Fatalf("expr type = %T, want DotIndexExpression", actual)
	}
}

func TestExpressionVisitorMixedBracketAndDotIndexExpression(t *testing.T) {
	ctx := parseExpression(t, `
{"outer": {"inner": "value"}}["outer"].inner
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(referenceexpr.DotIndexExpression); !ok {
		t.Fatalf("expr type = %T, want DotIndexExpression", actual)
	}
}

func TestExpressionVisitorIndexExpressionHasHigherPrecedenceThanPlus(t *testing.T) {
	ctx := parseExpression(t, `
"prefix" + {"name": "test"}.name
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(expression.PlusExpression); !ok {
		t.Fatalf("expr type = %T, want PlusExpression", actual)
	}
}

func TestExpressionVisitorIndexExpressionHasHigherPrecedenceThanEquals(t *testing.T) {
	ctx := parseExpression(t, `
{"name": "test"}.name == "test"
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.BOOLEAN_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.BOOLEAN_TYPE.Name())
	}
	if _, ok := actual.(expression.EqualsExpression); !ok {
		t.Fatalf("expr type = %T, want EqualsExpression", actual)
	}
}

func TestExpressionVisitorIndexExpressionHasHigherPrecedenceThanLogical(t *testing.T) {
	ctx := parseExpression(t, `
{"a": true}.a && {"b": false}.b
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.BOOLEAN_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.BOOLEAN_TYPE.Name())
	}
	if _, ok := actual.(expression.LogicalExpression); !ok {
		t.Fatalf("expr type = %T, want LogicalExpression", actual)
	}
}

func TestExpressionVisitorIndexOnParenthesizedExpression(t *testing.T) {
	ctx := parseExpression(t, `
({"name": "test"}).name
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(referenceexpr.DotIndexExpression); !ok {
		t.Fatalf("expr type = %T, want DotIndexExpression", actual)
	}
}

func TestExpressionVisitorPlusOnLeftOfIndexExpression(t *testing.T) {
	ctx := parseExpression(t, `
{"prefix": "hello"}.prefix + " world"
`)

	actual, err := CompileExpression(newVisitorContextWithScope(newCompileScopeForVisitorTests(t)), ctx)
	if err != nil {
		t.Fatalf("CompileExpression() error = %v", err)
	}
	if !actual.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if _, ok := actual.(expression.PlusExpression); !ok {
		t.Fatalf("expr type = %T, want PlusExpression", actual)
	}
}

func parseExpression(t *testing.T, input string) pmlantlr.IExpressionContext {
	t.Helper()

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	return parser.Expression()
}

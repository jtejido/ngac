package expression_test

import (
	"reflect"
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	referenceexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
)

func TestExpressionAllowedTypes(t *testing.T) {
	visitorCtx := newExpressionVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("a", compiler.NewVariable("a", typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(a) error = %v", err)
	}
	actual, err := visitorpkg.CompileExpressionExpected(visitorCtx, parseExpression(t, `a`), typepkg.STRING_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	want := referenceexpr.NewVariableReferenceExpression("a", typepkg.STRING_TYPE)
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("expression = %#v, want %#v", actual, want)
	}

	visitorCtx = newExpressionVisitorContext(t)
	listType := typepkg.ListOf(typepkg.STRING_TYPE)
	if err := visitorCtx.Scope().AddVariable("a", compiler.NewVariable("a", listType, false)); err != nil {
		t.Fatalf("AddVariable(a) error = %v", err)
	}
	actual, err = visitorpkg.CompileExpressionExpected(visitorCtx, parseExpression(t, `a`), listType)
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	want = referenceexpr.NewVariableReferenceExpression("a", listType)
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("expression = %#v, want %#v", actual, want)
	}
}

func TestExpressionDisallowedTypes(t *testing.T) {
	visitorCtx := newExpressionVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("a", compiler.NewVariable("a", typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(a) error = %v", err)
	}

	_, err := visitorpkg.CompileExpressionExpected(visitorCtx, parseExpression(t, `a`), typepkg.ListOf(typepkg.STRING_TYPE))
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
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "expected expression type []string, got string" {
		t.Fatalf("first error = %q, want %q", got, "expected expression type []string, got string")
	}
}

func TestCompileStringExpressionLiteral(t *testing.T) {
	visitorCtx := newExpressionVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionFromString(visitorCtx, `"test"`, typepkg.STRING_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionFromString() error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	want := literal.NewStringLiteralExpression("test")
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("expression = %#v, want %#v", actual, want)
	}
}

func TestCompileStringExpressionVarRef(t *testing.T) {
	visitorCtx := newExpressionVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("test", compiler.NewVariable("test", typepkg.STRING_TYPE, true)); err != nil {
		t.Fatalf("AddVariable(test) error = %v", err)
	}
	actual, err := visitorpkg.CompileExpressionFromString(visitorCtx, `test`, typepkg.STRING_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionFromString() error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	want := referenceexpr.NewVariableReferenceExpression("test", typepkg.STRING_TYPE)
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("expression = %#v, want %#v", actual, want)
	}
}

func TestCompileStringExpressionFuncInvoke(t *testing.T) {
	visitorCtx := newExpressionVisitorContext(t)
	signature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"test",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{},
		nil,
	)
	if err := visitorCtx.Scope().AddOperation("test", signature); err != nil {
		t.Fatalf("AddOperation(test) error = %v", err)
	}

	actual, err := visitorpkg.CompileExpressionFromString(visitorCtx, `test()`, typepkg.STRING_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionFromString() error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	want := expression.NewOperationInvokeExpression(signature.Name(), map[string]expression.Expression{}, signature.ReturnType())
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("expression = %#v, want %#v", actual, want)
	}
}

func TestCompileStringExpressionNonStringError(t *testing.T) {
	visitorCtx := newExpressionVisitorContext(t)
	_, err := visitorpkg.CompileExpressionFromString(visitorCtx, `"test" == "test"`, typepkg.STRING_TYPE)
	if err == nil {
		t.Fatal("CompileExpressionFromString() error = nil, want PMLCompilationRuntimeException")
	}
	compilationErr, ok := err.(*pmlexception.PMLCompilationRuntimeException)
	if !ok {
		t.Fatalf("CompileExpressionFromString() error = %T, want *PMLCompilationRuntimeException", err)
	}
	if len(compilationErr.Errors()) != 1 {
		t.Fatalf("error count = %d, want 1", len(compilationErr.Errors()))
	}

	visitorCtx = newExpressionVisitorContext(t)
	_, err = visitorpkg.CompileExpressionFromString(visitorCtx, `["a", "b"]`, typepkg.STRING_TYPE)
	if err == nil {
		t.Fatal("CompileExpressionFromString() error = nil, want PMLCompilationRuntimeException")
	}
	compilationErr, ok = err.(*pmlexception.PMLCompilationRuntimeException)
	if !ok {
		t.Fatalf("CompileExpressionFromString() error = %T, want *PMLCompilationRuntimeException", err)
	}
	if len(compilationErr.Errors()) != 1 {
		t.Fatalf("error count = %d, want 1", len(compilationErr.Errors()))
	}
}

func compileExpressionWithContext(visitorCtx *pmlcontext.VisitorContext, input string, expectedType typepkg.Type) (expression.Expression, error) {
	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	return visitorpkg.CompileExpressionExpected(visitorCtx, parser.Expression(), expectedType)
}

package operation_test

import (
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
)

func TestAnyTypeOperationOpWithObjectTypeParameter(t *testing.T) {
	functionSignature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"testOp",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{
			param.NewFormalParameter("a", typepkg.ANY_TYPE),
		},
		nil,
	)

	compileScope := newAnyTypeOperationCompileScope(t)
	if err := compileScope.AddOperation("testOp", functionSignature); err != nil {
		t.Fatalf("AddOperation(testOp) error = %v", err)
	}
	visitorContext := pmlcontext.NewVisitorContext(compileScope)

	testCalls := []string{
		`testOp(a="string value")`,
		`testOp(a="value2")`,
		`testOp(a=true)`,
		`testOp(a=["a", "b", "c"])`,
		`testOp(a={"key": "value"})`,
	}

	for _, call := range testCalls {
		actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseOperationExpression(t, call), typepkg.STRING_TYPE)
		if err != nil {
			t.Fatalf("CompileExpressionExpected(%q) error = %v", call, err)
		}
		if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
			t.Fatalf("error count after %q = %d, want 0", call, got)
		}
		if _, ok := actual.(expression.OperationInvokeExpression); !ok {
			t.Fatalf("expression type for %q = %T, want OperationInvokeExpression", call, actual)
		}
		if !actual.Type().Equals(typepkg.STRING_TYPE) {
			t.Fatalf("expression type for %q = %s, want %s", call, actual.Type().Name(), typepkg.STRING_TYPE.Name())
		}
	}
}

func TestAnyTypeOperationOpWithObjectTypeReturnValue(t *testing.T) {
	functionSignature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"returningOp",
		typepkg.ANY_TYPE,
		[]param.FormalParameter{},
		nil,
	)

	compileScope := newAnyTypeOperationCompileScope(t)
	if err := compileScope.AddOperation("returningOp", functionSignature); err != nil {
		t.Fatalf("AddOperation(returningOp) error = %v", err)
	}
	visitorContext := pmlcontext.NewVisitorContext(compileScope)

	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseOperationExpression(t, `returningOp()`), typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(returningOp()) error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count after returningOp() = %d, want 0", got)
	}
	if _, ok := actual.(expression.OperationInvokeExpression); !ok {
		t.Fatalf("expression type = %T, want OperationInvokeExpression", actual)
	}
	if !actual.Type().Equals(typepkg.ANY_TYPE) {
		t.Fatalf("expression type = %s, want %s", actual.Type().Name(), typepkg.ANY_TYPE.Name())
	}

	testContexts := []string{
		`"prefix_" + returningOp()`,
		`returningOp() == "expected"`,
		`[returningOp()]`,
		`{"key": returningOp()}`,
	}

	for _, input := range testContexts {
		actual, err := visitorpkg.CompileExpression(visitorContext, parseOperationExpression(t, input))
		if err != nil {
			t.Fatalf("CompileExpression(%q) error = %v", input, err)
		}
		if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
			t.Fatalf("error count after %q = %d, want 0", input, got)
		}
		if actual == nil {
			t.Fatalf("CompileExpression(%q) = nil, want expression", input)
		}
	}
}

func TestAnyTypeOperationOpWithHeterogeneousCollectionParameters(t *testing.T) {
	functionSignature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"listMapFunction",
		typepkg.ANY_TYPE,
		[]param.FormalParameter{
			param.NewFormalParameter("a", typepkg.ListOf(typepkg.ANY_TYPE)),
			param.NewFormalParameter("b", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE)),
		},
		nil,
	)

	compileScope := newAnyTypeOperationCompileScope(t)
	if err := compileScope.AddOperation("listMapFunction", functionSignature); err != nil {
		t.Fatalf("AddOperation(listMapFunction) error = %v", err)
	}
	visitorContext := pmlcontext.NewVisitorContext(compileScope)

	functionCall := `
listMapFunction(
    a=["string", "value", true],
    b={
        "string": "value",
        "string2": "value2",
        "boolean": true,
        "array": ["a", "b", "c"]
    }
)
`

	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseOperationExpression(t, functionCall), typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(listMapFunction) error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if _, ok := actual.(expression.OperationInvokeExpression); !ok {
		t.Fatalf("expression type = %T, want OperationInvokeExpression", actual)
	}
	if !actual.Type().Equals(typepkg.ANY_TYPE) {
		t.Fatalf("expression type = %s, want %s", actual.Type().Name(), typepkg.ANY_TYPE.Name())
	}
}

func TestAnyTypeOperationOpWithNestedObjectTypeParameters(t *testing.T) {
	functionSignature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"nestedFunction",
		typepkg.ListOf(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE)),
		[]param.FormalParameter{
			param.NewFormalParameter("a", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ListOf(typepkg.ANY_TYPE))),
		},
		nil,
	)

	compileScope := newAnyTypeOperationCompileScope(t)
	if err := compileScope.AddOperation("nestedFunction", functionSignature); err != nil {
		t.Fatalf("AddOperation(nestedFunction) error = %v", err)
	}
	visitorContext := pmlcontext.NewVisitorContext(compileScope)

	functionCall := `
nestedFunction(a={
    "array1": ["one", "two", true],
    "array2": [{
        "nested": "value"
    }, "value2", ["a", "b", "c"]]
})
`

	wantType := typepkg.ListOf(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseOperationExpression(t, functionCall), wantType)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(nestedFunction) error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if _, ok := actual.(expression.OperationInvokeExpression); !ok {
		t.Fatalf("expression type = %T, want OperationInvokeExpression", actual)
	}
	if !actual.Type().Equals(wantType) {
		t.Fatalf("expression type = %s, want %s", actual.Type().Name(), wantType.Name())
	}
}

func TestAnyTypeOperationOpWithTypeSpecificParameter(t *testing.T) {
	operationSignature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"anyParamFunction",
		typepkg.ANY_TYPE,
		[]param.FormalParameter{
			param.NewFormalParameter("a", typepkg.STRING_TYPE),
			param.NewFormalParameter("b", typepkg.ANY_TYPE),
		},
		nil,
	)

	compileScope := newAnyTypeOperationCompileScope(t)
	if err := compileScope.AddOperation("anyParamFunction", operationSignature); err != nil {
		t.Fatalf("AddOperation(anyParamFunction) error = %v", err)
	}
	visitorContext := pmlcontext.NewVisitorContext(compileScope)

	validCalls := []string{
		`anyParamFunction(a="string", b="value")`,
		`anyParamFunction(a="string", b=true)`,
		`anyParamFunction(a="string", b=["a", "b", "c"])`,
		`anyParamFunction(a="string", b={"key": "value"})`,
	}

	for _, call := range validCalls {
		actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseOperationExpression(t, call), typepkg.ANY_TYPE)
		if err != nil {
			t.Fatalf("CompileExpressionExpected(%q) error = %v", call, err)
		}
		if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
			t.Fatalf("error count after %q = %d, want 0", call, got)
		}
		if actual == nil {
			t.Fatalf("CompileExpressionExpected(%q) = nil, want expression", call)
		}
	}

	invalidCtx := parseOperationExpression(t, `anyParamFunction(true, "string")`)
	if _, err := visitorpkg.CompileExpressionExpected(visitorContext, invalidCtx, typepkg.ANY_TYPE); err == nil {
		t.Fatal("CompileExpressionExpected(invalid call) error = nil, want PMLCompilationRuntimeException")
	} else if _, ok := err.(*pmlexception.PMLCompilationRuntimeException); !ok {
		t.Fatalf("CompileExpressionExpected(invalid call) error = %T, want *PMLCompilationRuntimeException", err)
	}
}

func newAnyTypeOperationCompileScope(t *testing.T) *pmlscope.CompileScope {
	t.Helper()

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	return compileScope
}

func parseOperationExpression(t *testing.T, input string) pmlantlr.IExpressionContext {
	t.Helper()

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	return parser.Expression()
}

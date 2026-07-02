package expression_test

import (
	"reflect"
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	referenceexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
	adminop "github.com/jtejido/ngac/pkg/core/pap/pml/operation/admin"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	stmtop "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

var (
	opInvokeExprArgA = param.NewFormalParameter("a", typepkg.STRING_TYPE)
	opInvokeExprArgB = param.NewFormalParameter("b", typepkg.STRING_TYPE)

	voidFunc = adminop.NewPMLStmtsAdminOperation(
		"voidFunc",
		typepkg.VOID_TYPE,
		[]param.FormalParameter{opInvokeExprArgA, opInvokeExprArgB},
		nil,
		statement.NewPMLStatementBlock(
			stmtop.NewCreatePolicyClassStatement(referenceexpr.NewVariableReferenceExpression("a", typepkg.STRING_TYPE)),
			stmtop.NewCreatePolicyClassStatement(referenceexpr.NewVariableReferenceExpression("b", typepkg.STRING_TYPE)),
		),
	)

	stringFunc = adminop.NewPMLStmtsAdminOperation(
		"stringFunc",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{opInvokeExprArgA, opInvokeExprArgB},
		nil,
		statement.NewPMLStatementBlock(
			basicstmt.NewVariableAssignmentStatement("x", false, literal.NewStringLiteralExpression("test")),
			basicstmt.NewReturnStatement(literal.NewStringLiteralExpression("test_ret")),
		),
	)
)

func TestOperationInvokeExpressionVoidReturnType(t *testing.T) {
	visitorContext := newOperationInvokeVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `voidFunc(a="a", b="b")`), typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	want := expression.NewOperationInvokeExpression(
		voidFunc.GetSignature().Name(),
		map[string]expression.Expression{
			"a": literal.NewStringLiteralExpression("a"),
			"b": literal.NewStringLiteralExpression("b"),
		},
		typepkg.VOID_TYPE,
	)
	if !reflect.DeepEqual(want, actual) {
		t.Fatalf("expression = %#v, want %#v", actual, want)
	}
	if actual.Type().Name() != typepkg.VOID_TYPE.Name() {
		t.Fatalf("expression type = %s, want %s", actual.Type().Name(), typepkg.VOID_TYPE.Name())
	}

	pap := newOperationInvokeTestPAP(t)
	if err := pap.Modify().Operations().CreateOperation(voidFunc); err != nil {
		t.Fatalf("CreateOperation(voidFunc) error = %v", err)
	}
	executionContext, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByID(0), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	value, err := actual.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if value != nil {
		t.Fatalf("Execute() = %#v, want nil", value)
	}
}

func TestOperationInvokeExpressionOperationNotInScope(t *testing.T) {
	visitorCtx := pmlcontext.NewVisitorContext(newEmptyOperationInvokeCompileScope(t))
	_, err := visitorpkg.CompileExpressionExpected(visitorCtx, parseExpression(t, `voidFunc("a", "b")`), typepkg.ANY_TYPE)
	if err == nil {
		t.Fatal("CompileExpressionExpected() error = nil, want compilation error")
	}
	assertFirstCompilationErrorMessage(t, err, "unknown operation 'voidFunc' in scope")
}

func TestOperationInvokeExpressionWrongNumberOfArgs(t *testing.T) {
	visitorCtx := newOperationInvokeVisitorContext(t)
	_, err := visitorpkg.CompileExpressionExpected(visitorCtx, parseExpression(t, `voidFunc(a="a")`), typepkg.ANY_TYPE)
	if err == nil {
		t.Fatal("CompileExpressionExpected() error = nil, want compilation error")
	}
	assertFirstCompilationErrorMessage(t, err, "required formal parameters: [a, b], got: [a]")
}

func TestOperationInvokeExpressionWrongArgType(t *testing.T) {
	visitorCtx := newOperationInvokeVisitorContext(t)
	_, err := visitorpkg.CompileExpressionExpected(visitorCtx, parseExpression(t, `voidFunc(a="a", b=["b", "c"])`), typepkg.ANY_TYPE)
	if err == nil {
		t.Fatal("CompileExpressionExpected() error = nil, want compilation error")
	}
	assertFirstCompilationErrorMessage(t, err, "expected expression type string, got []string")
}

func TestOperationInvokeExpressionExecuteReturnValue(t *testing.T) {
	visitorContext := newOperationInvokeVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `stringFunc(a="a", b="b")`), typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if actual.Type().Name() != typepkg.STRING_TYPE.Name() {
		t.Fatalf("expression type = %s, want %s", actual.Type().Name(), typepkg.STRING_TYPE.Name())
	}
}

func TestOperationInvokeExpressionExecuteWithOperationExecutor(t *testing.T) {
	visitorContext := newOperationInvokeVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `stringFunc(a="a", b="b")`), typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	pap := newOperationInvokeTestPAP(t)
	if err := pap.Modify().Operations().CreateOperation(stringFunc); err != nil {
		t.Fatalf("CreateOperation(stringFunc) error = %v", err)
	}
	executionContext, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByID(0), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	value, err := actual.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if value != "test_ret" {
		t.Fatalf("Execute() = %#v, want %q", value, "test_ret")
	}
}

func TestOperationInvokeExpressionChainMethodCall(t *testing.T) {
	input := `
a(x="123")

adminop c(string x) string {
    return "c" + x
}

adminop b(string x, string y) {
    create PC c(x=x)
    create PC c(x=y)
}

adminop a(string x) {
    x = "x"
    y := "y"

    b(x=x, y=y)
}
`
	pap := newOperationInvokeTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireNodeExistsByName(t, pap, "cx")
	requireNodeExistsByName(t, pap, "cy")
}

func TestOperationInvokeExpressionReassignArgValueInOperationDoesNotUpdateVariableOutsideOfScope(t *testing.T) {
	input := `
x := "test"
a(x=x)
create pc x
adminop a(string x) {
    x = "x"
}
`
	pap := newOperationInvokeTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireNodeMissingByName(t, pap, "x")
	requireNodeExistsByName(t, pap, "test")
}

func TestOperationInvokeExpressionReturnInIf(t *testing.T) {
	input := `
adminop a() {
    if true {
        return
    }

    create pc "pc1"
}

a()
`
	pap := newOperationInvokeTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireNodeMissingByName(t, pap, "pc1")
}

func TestOperationInvokeExpressionScopeIsNotCopiedToOperationInvokeExpression(t *testing.T) {
	input := `
adminop op1() {
    x := ""
    op2()
}

adminop op2() {
    x := ""
}

op1()
`
	pap := newOperationInvokeTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
}

func newOperationInvokeVisitorContext(t *testing.T) *pmlcontext.VisitorContext {
	t.Helper()

	compileScope := newEmptyOperationInvokeCompileScope(t)
	if err := compileScope.AddOperation(voidFunc.GetName(), voidFunc.GetSignature()); err != nil {
		t.Fatalf("AddOperation(voidFunc) error = %v", err)
	}
	if err := compileScope.AddOperation(stringFunc.GetName(), stringFunc.GetSignature()); err != nil {
		t.Fatalf("AddOperation(stringFunc) error = %v", err)
	}
	return pmlcontext.NewVisitorContext(compileScope)
}

func newEmptyOperationInvokeCompileScope(t *testing.T) *pmlscope.CompileScope {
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

func newOperationInvokeTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func assertFirstCompilationErrorMessage(t *testing.T, err error, want string) {
	t.Helper()
	compilationErr, ok := err.(*pmlexception.PMLCompilationRuntimeException)
	if !ok {
		t.Fatalf("error type = %T, want *PMLCompilationRuntimeException", err)
	}
	if len(compilationErr.Errors()) == 0 {
		t.Fatal("error count = 0, want at least 1")
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != want {
		t.Fatalf("first error = %q, want %q", got, want)
	}
}

func requireNodeExistsByName(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%s) error = %v", name, err)
	}
	if !exists {
		t.Fatalf("expected node %q to exist", name)
	}
}

func requireNodeMissingByName(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%s) error = %v", name, err)
	}
	if exists {
		t.Fatalf("expected node %q to be missing", name)
	}
}

package visitor

import (
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	expressionpkg "github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literal "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

var (
	opInvokeA = param.NewFormalParameter("a", typepkg.STRING_TYPE)
	opInvokeB = param.NewFormalParameter("b", typepkg.STRING_TYPE)
	opInvokeC = param.NewFormalParameter("c", typepkg.ListOf(typepkg.STRING_TYPE))
)

func TestOperationInvokeStmtVisitorSuccess(t *testing.T) {
	ctx := parseStatement(t, `
func1(a="a", b="b", c=["c", "d"])
`)

	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func1", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func1",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{opInvokeA, opInvokeB, opInvokeC},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func1) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)

	stmt, err := visitOperationInvokeStatement(visitorCtx, ctx)
	if err != nil {
		t.Fatalf("VisitOperationInvokeStatement() error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	actualStmt, ok := stmt.(operationInvokeStatement)
	if !ok {
		t.Fatalf("statement type = %T, want operationInvokeStatement", stmt)
	}
	actualExpr, ok := actualStmt.expr.(expressionpkg.OperationInvokeExpression)
	if !ok {
		t.Fatalf("expr type = %T, want OperationInvokeExpression", actualStmt.expr)
	}
	if actualExpr.Name() != "func1" {
		t.Fatalf("expr name = %q, want %q", actualExpr.Name(), "func1")
	}
	if actualExpr.Type().Name() != typepkg.STRING_TYPE.Name() {
		t.Fatalf("expr type = %s, want %s", actualExpr.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	argsMap := actualExpr.ActualArgsMap()
	if len(argsMap) != 3 {
		t.Fatalf("arg count = %d, want 3", len(argsMap))
	}
	if got := argsMap["a"].String(); got != literal.NewStringLiteralExpression("a").String() {
		t.Fatalf("arg a = %q, want %q", got, literal.NewStringLiteralExpression("a").String())
	}
	if got := argsMap["b"].String(); got != literal.NewStringLiteralExpression("b").String() {
		t.Fatalf("arg b = %q, want %q", got, literal.NewStringLiteralExpression("b").String())
	}
	if got := argsMap["c"].String(); got != literal.NewArrayLiteralExpression([]expressionpkg.Expression{
		literal.NewStringLiteralExpression("c"),
		literal.NewStringLiteralExpression("d"),
	}, typepkg.STRING_TYPE).String() {
		t.Fatalf("arg c = %q, want array literal", got)
	}
}

func TestOperationInvokeStmtVisitorOperationDoesNotExist(t *testing.T) {
	visitorCtx := newVisitorContextWithScope(newCompileScopeForVisitorTests(t))

	assertCompilationErrorWithContext(t, visitorCtx, `
func1("a", "b", ["c", "d"])
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "unknown operation 'func1' in scope")
}

func TestOperationInvokeStmtVisitorWrongNumberOfArgs(t *testing.T) {
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func1", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func1",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{opInvokeA, opInvokeB, opInvokeC},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func1) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)

	assertCompilationErrorWithContext(t, visitorCtx, `
func1(a="a", b="b")
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "required formal parameters: [a, b, c], got: [a, b]")
}

func TestOperationInvokeStmtVisitorWrongArgType(t *testing.T) {
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func1", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func1",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{opInvokeA, opInvokeB, opInvokeC},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func1) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)

	assertCompilationErrorWithContext(t, visitorCtx, `
func1(a="a", b="b", c=true)
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "expected expression type []string, got bool")
}

func TestOperationInvokeStmtVisitorOptionalParamCanBeOmitted(t *testing.T) {
	required := param.NewFormalParameter("a", typepkg.STRING_TYPE)
	optional := param.NewOptionalFormalParameter("b", typepkg.STRING_TYPE, false)
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func2", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func2",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{required, optional},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func2) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)
	stmtCtx := parseStatement(t, `
func2(a="a")
`)

	stmt, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
	if err != nil {
		t.Fatalf("VisitOperationInvokeStatement() error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	actual := stmt.(operationInvokeStatement).expr.(expressionpkg.OperationInvokeExpression)
	if len(actual.ActualArgsMap()) != 1 || actual.ActualArgsMap()["a"].String() != literal.NewStringLiteralExpression("a").String() {
		t.Fatalf("actual args = %#v, want only a", actual.ActualArgsMap())
	}
}

func TestOperationInvokeStmtVisitorOptionalParamCanBeProvided(t *testing.T) {
	required := param.NewFormalParameter("a", typepkg.STRING_TYPE)
	optional := param.NewOptionalFormalParameter("b", typepkg.STRING_TYPE, false)
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func2", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func2",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{required, optional},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func2) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)
	stmtCtx := parseStatement(t, `
func2(a="a", b="b")
`)

	stmt, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
	if err != nil {
		t.Fatalf("VisitOperationInvokeStatement() error = %v", err)
	}
	actual := stmt.(operationInvokeStatement).expr.(expressionpkg.OperationInvokeExpression)
	if len(actual.ActualArgsMap()) != 2 {
		t.Fatalf("arg count = %d, want 2", len(actual.ActualArgsMap()))
	}
}

func TestOperationInvokeStmtVisitorRequiredParamMissingWhenOptionalPresent(t *testing.T) {
	required := param.NewFormalParameter("a", typepkg.STRING_TYPE)
	optional := param.NewOptionalFormalParameter("b", typepkg.STRING_TYPE, false)
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func2", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func2",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{required, optional},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func2) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)

	assertCompilationErrorWithContext(t, visitorCtx, `
func2(b="b")
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "required formal parameters: [a], got: [b]")
}

func TestOperationInvokeStmtVisitorUnknownParamName(t *testing.T) {
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func1", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func1",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{opInvokeA, opInvokeB, opInvokeC},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func1) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)

	assertCompilationErrorWithContext(t, visitorCtx, `
func1(a="a", b="b", c=["c", "d"], unknown="x")
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "unknown parameter 'unknown' for operation 'func1'")
}

func TestOperationInvokeStmtVisitorDuplicateArgName(t *testing.T) {
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func1", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func1",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{opInvokeA, opInvokeB, opInvokeC},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func1) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)

	assertCompilationErrorWithContext(t, visitorCtx, `
func1(a="first", a="second", b="b", c=["c", "d"])
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "duplicate argument 'a' for operation 'func1'")
}

func TestOperationInvokeStmtVisitorMultipleArgTypeErrors(t *testing.T) {
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func1", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func1",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{opInvokeA, opInvokeB, opInvokeC},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func1) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)

	assertCompilationErrorWithContext(t, visitorCtx, `
func1(a=true, b=true, c=["c", "d"])
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
		return err
	}, 2, "expected expression type string, got bool", "expected expression type string, got bool")
}

func TestOperationInvokeStmtVisitorNoArgs(t *testing.T) {
	compileScope := newCompileScopeForVisitorTests(t)
	if err := compileScope.AddOperation("func1", pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		"func1",
		typepkg.STRING_TYPE,
		[]param.FormalParameter{},
		nil,
	)); err != nil {
		t.Fatalf("AddOperation(func1) error = %v", err)
	}
	visitorCtx := newVisitorContextWithScope(compileScope)
	stmtCtx := parseStatement(t, `
func1()
`)

	stmt, err := visitOperationInvokeStatement(visitorCtx, stmtCtx)
	if err != nil {
		t.Fatalf("VisitOperationInvokeStatement() error = %v", err)
	}
	actual := stmt.(operationInvokeStatement).expr.(expressionpkg.OperationInvokeExpression)
	if len(actual.ActualArgsMap()) != 0 {
		t.Fatalf("arg count = %d, want 0", len(actual.ActualArgsMap()))
	}
}

func visitOperationInvokeStatement(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) (statement.PMLStatement, error) {
	basicCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext)
	opCtx := basicCtx.OperationInvokeStatement().(*pmlantlr.OperationInvokeStatementContext)
	return NewOperationInvokeStmtVisitor(visitorCtx).VisitOperationInvokeStatement(opCtx)
}

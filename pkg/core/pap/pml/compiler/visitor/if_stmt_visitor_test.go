package visitor

import (
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	literal "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestIfStmtVisitorSuccess(t *testing.T) {
	ctx := parseStatement(t, `
if true {
    x := "a"
} else if false {
    x := "b"
} else {
    x := "c"
}
`)
	visitorCtx := newVisitorContext(t)
	ifCtx := ctx.BasicStatement().(*pmlantlr.BasicStatementContext).IfStatement().(*pmlantlr.IfStatementContext)

	stmt, err := NewIfStmtVisitor(visitorCtx).VisitIfStatement(ifCtx)
	if err != nil {
		t.Fatalf("VisitIfStatement() error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	expected := basic.NewIfStatement(
		basic.NewConditionalBlock(
			literal.NewBoolLiteralExpression(true),
			statement.NewPMLStatementBlock(
				basic.NewShortDeclarationStatement("x", literal.NewStringLiteralExpression("a")),
			),
		),
		[]basic.ConditionalBlock{
			basic.NewConditionalBlock(
				literal.NewBoolLiteralExpression(false),
				statement.NewPMLStatementBlock(
					basic.NewShortDeclarationStatement("x", literal.NewStringLiteralExpression("b")),
				),
			),
		},
		statement.NewPMLStatementBlock(
			basic.NewShortDeclarationStatement("x", literal.NewStringLiteralExpression("c")),
		),
	)
	if stmt.String() != expected.String() {
		t.Fatalf("statement = %q, want %q", stmt.String(), expected.String())
	}
}

func TestIfStmtVisitorConditionExpressionsNotBool(t *testing.T) {
	assertCompilationError(t, `
if "a" {
    x := "a"
} else if "b" {
    x := "b"
} else {
    x := "c"
}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		ifCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).IfStatement().(*pmlantlr.IfStatementContext)
		_, err := NewIfStmtVisitor(visitorCtx).VisitIfStatement(ifCtx)
		return err
	}, "expected expression type bool, got string")
}

func TestIfStmtVisitorMultipleBodyStmtErrors(t *testing.T) {
	assertCompilationError(t, `
if true {
    badOp1()
    badOp2()
}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		ifCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).IfStatement().(*pmlantlr.IfStatementContext)
		_, err := NewIfStmtVisitor(visitorCtx).VisitIfStatement(ifCtx)
		return err
	}, "unknown operation 'badOp1' in scope", "unknown operation 'badOp2' in scope")
}

func TestIfStmtVisitorErrorsAcrossBranches(t *testing.T) {
	assertCompilationError(t, `
if true {
    badOp1()
} else {
    badOp2()
}
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		ifCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext).IfStatement().(*pmlantlr.IfStatementContext)
		_, err := NewIfStmtVisitor(visitorCtx).VisitIfStatement(ifCtx)
		return err
	}, "unknown operation 'badOp1' in scope", "unknown operation 'badOp2' in scope")
}

func TestIfStmtVisitorReturnVoidInIf(t *testing.T) {
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	input := `
adminop f1() {
    if true {
        return
    }

    create PC "pc1"
}

f1()
`
	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	errorLog := compilererror.NewErrorLog()
	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	visitorCtx := pmlcontext.NewVisitorContextFull(tokens, compileScope, errorLog, nil)
	compiled, err := NewPMLVisitor(visitorCtx).VisitPml(parser.Pml().(*pmlantlr.PmlContext))
	if err != nil {
		t.Fatalf("VisitPml() error = %v", err)
	}
	if got := len(errorLog.Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	execCtx, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByID(0), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	stmtResult, err := execCtx.ExecuteStatements(compiled, arg.NewArgs())
	if err != nil {
		t.Fatalf("ExecuteStatements() error = %v", err)
	}
	if _, ok := stmtResult.(result.VoidResult); !ok {
		t.Fatalf("ExecuteStatements() result = %T, want VoidResult", stmtResult)
	}
	exists, err := pap.Query().Graph().NodeExistsByName("pc1")
	if err != nil {
		t.Fatalf("NodeExistsByName(pc1) error = %v", err)
	}
	if exists {
		t.Fatal("expected node pc1 to not exist")
	}
}

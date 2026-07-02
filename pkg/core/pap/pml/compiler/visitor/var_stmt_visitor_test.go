package visitor

import (
	"fmt"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	compilerpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	literal "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

func TestVarStmtVisitorVarDeclarationSuccess(t *testing.T) {
	stmtCtx := parseStatement(t, `
var x = "a"
`)
	visitorCtx := newVisitorContext(t)

	stmt, err := visitVarStatement(visitorCtx, stmtCtx)
	if err != nil {
		t.Fatalf("visit var declaration error = %v", err)
	}
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if !visitorCtx.Scope().VariableExists("x") {
		t.Fatal("expected variable x to exist")
	}
	variable, err := visitorCtx.Scope().GetVariable("x")
	if err != nil {
		t.Fatalf("GetVariable(x) error = %v", err)
	}
	if variable.IsConst() {
		t.Fatal("expected variable x to be non-const")
	}
	if _, ok := stmt.(basicstmt.VariableDeclarationStatement); !ok {
		t.Fatalf("statement type = %T, want VariableDeclarationStatement", stmt)
	}
}

func TestVarStmtVisitorVarDeclarationReassign(t *testing.T) {
	visitorCtx := newVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("x", compilerpkg.NewVariable("x", typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(x) error = %v", err)
	}
	assertCompilationErrorWithContext(t, visitorCtx, `
var x = "a"
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitVarStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "variable 'x' already defined in scope")
}

func TestVarStmtVisitorVarDeclarationReassignConstant(t *testing.T) {
	visitorCtx := newVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("x", compilerpkg.NewVariable("x", typepkg.STRING_TYPE, true)); err != nil {
		t.Fatalf("AddVariable(x) error = %v", err)
	}
	assertCompilationErrorWithContext(t, visitorCtx, `
var x = "a"
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitVarStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "variable 'x' already defined in scope")
}

func TestVarStmtVisitorVarDeclarationReassignInBlock(t *testing.T) {
	visitorCtx := newVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("x", compilerpkg.NewVariable("x", typepkg.STRING_TYPE, true)); err != nil {
		t.Fatalf("AddVariable(x) error = %v", err)
	}
	assertCompilationErrorWithContext(t, visitorCtx, `
var (
    x = "a"
    x = "b"
)
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitVarStatement(visitorCtx, stmtCtx)
		return err
	}, 2, "variable 'x' already defined in scope", "variable 'x' already defined in scope")
}

func TestVarStmtVisitorVarDeclarationMultipleVarSpecErrors(t *testing.T) {
	visitorCtx := newVisitorContext(t)
	assertCompilationErrorWithContext(t, visitorCtx, `
var (
    x = unknownVar1
    y = unknownVar2
)
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitVarStatement(visitorCtx, stmtCtx)
		return err
	}, 2, "unknown variable 'unknownVar1' in scope", "unknown variable 'unknownVar2' in scope")
}

func TestVarStmtVisitorShortDeclarationSuccess(t *testing.T) {
	stmtCtx := parseStatement(t, `
x := "a"
`)
	visitorCtx := newVisitorContext(t)

	stmt, err := visitVarStatement(visitorCtx, stmtCtx)
	if err != nil {
		t.Fatalf("visit short declaration error = %v", err)
	}
	if !visitorCtx.Scope().VariableExists("x") {
		t.Fatal("expected variable x to exist")
	}
	variable, err := visitorCtx.Scope().GetVariable("x")
	if err != nil {
		t.Fatalf("GetVariable(x) error = %v", err)
	}
	if variable.IsConst() {
		t.Fatal("expected variable x to be non-const")
	}
	if stmt.String() != basicstmt.NewShortDeclarationStatement("x", literal.NewStringLiteralExpression("a")).String() {
		t.Fatalf("statement = %q, want short declaration", stmt.String())
	}
}

func TestVarStmtVisitorShortDeclarationReassign(t *testing.T) {
	visitorCtx := newVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("x", compilerpkg.NewVariable("x", typepkg.STRING_TYPE, true)); err != nil {
		t.Fatalf("AddVariable(x) error = %v", err)
	}
	assertCompilationErrorWithContext(t, visitorCtx, `
x := "a"
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitVarStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "variable x already exists")
}

func TestVarStmtVisitorVariableAssignmentSuccess(t *testing.T) {
	stmtCtx := parseStatement(t, `
x = "a"
`)
	visitorCtx := newVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("x", compilerpkg.NewVariable("x", typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(x) error = %v", err)
	}

	stmt, err := visitVarStatement(visitorCtx, stmtCtx)
	if err != nil {
		t.Fatalf("visit assignment error = %v", err)
	}
	if !visitorCtx.Scope().VariableExists("x") {
		t.Fatal("expected variable x to exist")
	}
	variable, err := visitorCtx.Scope().GetVariable("x")
	if err != nil {
		t.Fatalf("GetVariable(x) error = %v", err)
	}
	if variable.IsConst() {
		t.Fatal("expected variable x to be non-const")
	}
	if stmt.String() != basicstmt.NewVariableAssignmentStatement("x", false, literal.NewStringLiteralExpression("a")).String() {
		t.Fatalf("statement = %q, want %q", stmt.String(), basicstmt.NewVariableAssignmentStatement("x", false, literal.NewStringLiteralExpression("a")).String())
	}

	stmtCtx = parseStatement(t, `
x += "a"
`)
	visitorCtx = newVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("x", compilerpkg.NewVariable("x", typepkg.STRING_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(x) error = %v", err)
	}

	stmt, err = visitVarStatement(visitorCtx, stmtCtx)
	if err != nil {
		t.Fatalf("visit plus-assignment error = %v", err)
	}
	if stmt.String() != basicstmt.NewVariableAssignmentStatement("x", true, literal.NewStringLiteralExpression("a")).String() {
		t.Fatalf("statement = %q, want plus assignment", stmt.String())
	}
}

func TestVarStmtVisitorVariableDoesNotExist(t *testing.T) {
	visitorCtx := newVisitorContext(t)
	assertCompilationErrorWithContext(t, visitorCtx, `
x = "a"
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitVarStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "unknown variable 'x' in scope")
}

func TestVarStmtVisitorVariableIsConstant(t *testing.T) {
	visitorCtx := newVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable("x", compilerpkg.NewVariable("x", typepkg.STRING_TYPE, true)); err != nil {
		t.Fatalf("AddVariable(x) error = %v", err)
	}
	assertCompilationErrorWithContext(t, visitorCtx, `
x = "a"
`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
		_, err := visitVarStatement(visitorCtx, stmtCtx)
		return err
	}, 1, "cannot reassign const variable")
}

func visitVarStatement(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) (statement.PMLStatement, error) {
	basicCtx := stmtCtx.BasicStatement().(*pmlantlr.BasicStatementContext)
	switch {
	case basicCtx.VariableDeclarationStatement() != nil:
		switch typed := basicCtx.VariableDeclarationStatement().(type) {
		case *pmlantlr.VarDeclarationContext:
			return NewVarStmtVisitor(visitorCtx).VisitVarDeclaration(typed)
		case *pmlantlr.ShortDeclarationContext:
			return NewVarStmtVisitor(visitorCtx).VisitShortDeclaration(typed)
		}
	case basicCtx.VariableAssignmentStatement() != nil:
		return NewVarStmtVisitor(visitorCtx).VisitVariableAssignmentStatement(basicCtx.VariableAssignmentStatement().(*pmlantlr.VariableAssignmentStatementContext))
	}
	return nil, fmt.Errorf("unsupported var statement context")
}

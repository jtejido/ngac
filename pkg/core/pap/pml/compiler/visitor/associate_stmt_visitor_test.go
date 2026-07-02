package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestAssociateStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `associate "a" to "b" with ["c", "d"]`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewAssociateStmtVisitor(visitorCtx).VisitAssociateStatement(adminCtx.AssociateStatement().(*pmlantlr.AssociateStatementContext))
		if err != nil {
			t.Fatalf("VisitAssociateStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.AssociateStatement); !ok {
			t.Fatalf("statement type = %T, want AssociateStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `associate "a" to "b" with ["c", "d"]` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `associate "a" to "b" with ["c", "d"]`)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `associate ["a"] to "b" with ["c", "d"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewAssociateStmtVisitor(visitorCtx).VisitAssociateStatement(adminCtx.AssociateStatement().(*pmlantlr.AssociateStatementContext))
			return err
		}, "expected expression type string, got []string")

		assertCompilationError(t, `associate "a" to ["b"] with ["c", "d"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewAssociateStmtVisitor(visitorCtx).VisitAssociateStatement(adminCtx.AssociateStatement().(*pmlantlr.AssociateStatementContext))
			return err
		}, "expected expression type string, got []string")

		assertCompilationError(t, `associate "a" to "b" with "c"`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewAssociateStmtVisitor(visitorCtx).VisitAssociateStatement(adminCtx.AssociateStatement().(*pmlantlr.AssociateStatementContext))
			return err
		}, "expected expression type []string, got string")
	})
}

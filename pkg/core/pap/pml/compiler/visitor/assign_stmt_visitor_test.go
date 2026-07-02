package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestAssignStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `assign "a" to ["b", "c"]`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewAssignStmtVisitor(visitorCtx).VisitAssignStatement(adminCtx.AssignStatement().(*pmlantlr.AssignStatementContext))
		if err != nil {
			t.Fatalf("VisitAssignStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.AssignStatement); !ok {
			t.Fatalf("statement type = %T, want AssignStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `assign "a" to ["b", "c"]` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `assign "a" to ["b", "c"]`)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `assign "a" to "b"`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewAssignStmtVisitor(visitorCtx).VisitAssignStatement(adminCtx.AssignStatement().(*pmlantlr.AssignStatementContext))
			return err
		}, "expected expression type []string, got string")

		assertCompilationError(t, `assign ["a"] to "b"`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewAssignStmtVisitor(visitorCtx).VisitAssignStatement(adminCtx.AssignStatement().(*pmlantlr.AssignStatementContext))
			return err
		}, "expected expression type string, got []string")
	})
}

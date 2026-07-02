package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestDeleteStmtVisitor(t *testing.T) {
	t.Run("DeleteNode", func(t *testing.T) {
		stmtCtx := parseStatement(t, `delete if exists node "oa1"`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewDeleteStmtVisitor(visitorCtx).VisitDeleteStatement(adminCtx.DeleteStatement().(*pmlantlr.DeleteStatementContext))
		if err != nil {
			t.Fatalf("VisitDeleteStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.DeleteNodeStatement); !ok {
			t.Fatalf("statement type = %T, want DeleteNodeStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `delete if exists node "oa1"` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `delete if exists node "oa1"`)
		}
	})

	t.Run("DeleteObligation", func(t *testing.T) {
		stmtCtx := parseStatement(t, `delete obligation "test"`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewDeleteStmtVisitor(visitorCtx).VisitDeleteStatement(adminCtx.DeleteStatement().(*pmlantlr.DeleteStatementContext))
		if err != nil {
			t.Fatalf("VisitDeleteStatement() error = %v", err)
		}
		if _, ok := any(stmt).(statementoperation.DeleteObligationStatement); !ok {
			t.Fatalf("statement type = %T, want DeleteObligationStatement", stmt)
		}
	})

	t.Run("DeleteProhibition", func(t *testing.T) {
		stmtCtx := parseStatement(t, `delete prohibition "test"`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewDeleteStmtVisitor(visitorCtx).VisitDeleteStatement(adminCtx.DeleteStatement().(*pmlantlr.DeleteStatementContext))
		if err != nil {
			t.Fatalf("VisitDeleteStatement() error = %v", err)
		}
		if _, ok := any(stmt).(statementoperation.DeleteProhibitionStatement); !ok {
			t.Fatalf("statement type = %T, want DeleteProhibitionStatement", stmt)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `delete node ["oa1"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewDeleteStmtVisitor(visitorCtx).VisitDeleteStatement(adminCtx.DeleteStatement().(*pmlantlr.DeleteStatementContext))
			return err
		}, "expected expression type string, got []string")
	})
}

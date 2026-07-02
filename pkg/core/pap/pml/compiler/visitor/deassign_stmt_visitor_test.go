package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestDeassignStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `deassign "a" from ["b", "c"]`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewDeassignStmtVisitor(visitorCtx).VisitDeassignStatement(adminCtx.DeassignStatement().(*pmlantlr.DeassignStatementContext))
		if err != nil {
			t.Fatalf("VisitDeassignStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.DeassignStatement); !ok {
			t.Fatalf("statement type = %T, want DeassignStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `deassign "a" from ["b", "c"]` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `deassign "a" from ["b", "c"]`)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `deassign "a" from "c"`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewDeassignStmtVisitor(visitorCtx).VisitDeassignStatement(adminCtx.DeassignStatement().(*pmlantlr.DeassignStatementContext))
			return err
		}, "expected expression type []string, got string")

		assertCompilationError(t, `deassign ["a"] from ["b", "c"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewDeassignStmtVisitor(visitorCtx).VisitDeassignStatement(adminCtx.DeassignStatement().(*pmlantlr.DeassignStatementContext))
			return err
		}, "expected expression type string, got []string")
	})
}

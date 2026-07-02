package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestDissociateStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `dissociate "a" from "b"`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewDissociateStmtVisitor(visitorCtx).VisitDissociateStatement(adminCtx.DissociateStatement().(*pmlantlr.DissociateStatementContext))
		if err != nil {
			t.Fatalf("VisitDissociateStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.DissociateStatement); !ok {
			t.Fatalf("statement type = %T, want DissociateStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `dissociate "a" from "b"` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `dissociate "a" from "b"`)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `dissociate ["a"] from "b"`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewDissociateStmtVisitor(visitorCtx).VisitDissociateStatement(adminCtx.DissociateStatement().(*pmlantlr.DissociateStatementContext))
			return err
		}, "expected expression type string, got []string")

		assertCompilationError(t, `dissociate "a" from ["b"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewDissociateStmtVisitor(visitorCtx).VisitDissociateStatement(adminCtx.DissociateStatement().(*pmlantlr.DissociateStatementContext))
			return err
		}, "expected expression type string, got []string")
	})
}

package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestSetResourceAccessRightsStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `set resource access rights ["a", "b"]`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewSetResourceAccessRightsStmtVisitor(visitorCtx).VisitSetResourceAccessRightsStatement(adminCtx.SetResourceAccessRightsStatement().(*pmlantlr.SetResourceAccessRightsStatementContext))
		if err != nil {
			t.Fatalf("VisitSetResourceAccessRightsStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.SetResourceAccessRightsStatement); !ok {
			t.Fatalf("statement type = %T, want SetResourceAccessRightsStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `set resource access rights ["a", "b"]` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `set resource access rights ["a", "b"]`)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `set resource access rights "a"`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewSetResourceAccessRightsStmtVisitor(visitorCtx).VisitSetResourceAccessRightsStatement(adminCtx.SetResourceAccessRightsStatement().(*pmlantlr.SetResourceAccessRightsStatementContext))
			return err
		}, "expected expression type []string, got string")
	})
}

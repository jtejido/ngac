package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestCreatePolicyStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `create PC "test"`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreatePolicyStmtVisitor(visitorCtx).VisitCreatePolicyStatement(adminCtx.CreatePolicyStatement().(*pmlantlr.CreatePolicyStatementContext))
		if err != nil {
			t.Fatalf("VisitCreatePolicyStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.CreatePolicyClassStatement); !ok {
			t.Fatalf("statement type = %T, want CreatePolicyClassStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `create PC "test"` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `create PC "test"`)
		}
	})

	t.Run("InvalidNameExpression", func(t *testing.T) {
		assertCompilationError(t, `create PC ["test"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewCreatePolicyStmtVisitor(visitorCtx).VisitCreatePolicyStatement(adminCtx.CreatePolicyStatement().(*pmlantlr.CreatePolicyStatementContext))
			return err
		}, "expected expression type string, got []string")
	})
}

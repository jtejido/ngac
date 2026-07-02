package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestSetNodePropertiesStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `set properties of "o1" to {"a": "b"}`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewSetNodePropertiesStmtVisitor(visitorCtx).VisitSetNodePropertiesStatement(adminCtx.SetNodePropertiesStatement().(*pmlantlr.SetNodePropertiesStatementContext))
		if err != nil {
			t.Fatalf("VisitSetNodePropertiesStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.SetNodePropertiesStatement); !ok {
			t.Fatalf("statement type = %T, want SetNodePropertiesStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `set properties of "o1" to {"a": "b"}` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `set properties of "o1" to {"a": "b"}`)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `set properties of ["o1"] to {"a": "b"}`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewSetNodePropertiesStmtVisitor(visitorCtx).VisitSetNodePropertiesStatement(adminCtx.SetNodePropertiesStatement().(*pmlantlr.SetNodePropertiesStatementContext))
			return err
		}, "expected expression type string, got []string")

		assertCompilationError(t, `set properties of "o1" to ["a", "b"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewSetNodePropertiesStmtVisitor(visitorCtx).VisitSetNodePropertiesStatement(adminCtx.SetNodePropertiesStatement().(*pmlantlr.SetNodePropertiesStatementContext))
			return err
		}, "expected expression type map[string]string, got []string")
	})
}

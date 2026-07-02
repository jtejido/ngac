package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func TestCreateNonPCStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `create UA "ua1" in ["a"]`)
		visitorCtx := newVisitorContext(t)

		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateNonPCStmtVisitor(visitorCtx).VisitCreateNonPCStatement(adminCtx.CreateNonPCStatement().(*pmlantlr.CreateNonPCStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateNonPCStatement() error = %v", err)
		}
		if len(visitorCtx.ErrorLog().Errors()) != 0 {
			t.Fatalf("ErrorLog() len = %d, want 0", len(visitorCtx.ErrorLog().Errors()))
		}
		if _, ok := any(stmt).(statementoperation.CreateNonPCStatement); !ok {
			t.Fatalf("statement type = %T, want CreateNonPCStatement", stmt)
		}
		if got := stmt.ToFormattedString(0); got != `create UA "ua1" in ["a"]` {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, `create UA "ua1" in ["a"]`)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `create UA ["ua1"] in ["a"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewCreateNonPCStmtVisitor(visitorCtx).VisitCreateNonPCStatement(adminCtx.CreateNonPCStatement().(*pmlantlr.CreateNonPCStatementContext))
			return err
		}, "expected expression type string, got []string")

		assertCompilationError(t, `create UA "ua1" in "a"`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewCreateNonPCStmtVisitor(visitorCtx).VisitCreateNonPCStatement(adminCtx.CreateNonPCStatement().(*pmlantlr.CreateNonPCStatementContext))
			return err
		}, "expected expression type []string, got string")
	})
}

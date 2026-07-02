package visitor

import (
	"testing"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

func TestCreateProhibitionStmtVisitor(t *testing.T) {
	t.Run("NodeProhibitionSuccess", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create conj node prohibition "test"
deny "u1"
arset ["read"]
include ["oa1"]
exclude ["oa2"]`)
		visitorCtx := newVisitorContext(t)
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateProhibitionStmtVisitor(visitorCtx).VisitCreateProhibitionStatement(adminCtx.CreateProhibitionStatement().(*pmlantlr.CreateProhibitionStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateProhibitionStatement() error = %v", err)
		}
		want := "create conj node prohibition \"test\"\n" +
			"deny \"u1\"\n" +
			"arset [\"read\"]\n" +
			"include [\"oa1\"]\n" +
			"exclude [\"oa2\"]"
		if got := stmt.ToFormattedString(0); got != want {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, want)
		}
	})

	t.Run("ProcessProhibitionSuccess", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create disj process prohibition "test"
deny "u1" process "proc1"
arset ["read"]
include ["oa1"]
exclude ["oa2"]`)
		visitorCtx := newVisitorContext(t)
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateProhibitionStmtVisitor(visitorCtx).VisitCreateProhibitionStatement(adminCtx.CreateProhibitionStatement().(*pmlantlr.CreateProhibitionStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateProhibitionStatement() error = %v", err)
		}
		want := "create disj process prohibition \"test\"\n" +
			"deny \"u1\" process \"proc1\"\n" +
			"arset [\"read\"]\n" +
			"include [\"oa1\"]\n" +
			"exclude [\"oa2\"]"
		if got := stmt.ToFormattedString(0); got != want {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, want)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		assertCompilationError(t, `
create conj node prohibition ["test"]
deny "u1"
arset ["read"]
include ["oa1"]
exclude ["oa2"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewCreateProhibitionStmtVisitor(visitorCtx).VisitCreateProhibitionStatement(adminCtx.CreateProhibitionStatement().(*pmlantlr.CreateProhibitionStatementContext))
			return err
		}, "expected expression type string, got []string")

		assertCompilationError(t, `
create conj node prohibition "test"
deny ["u1"]
arset ["read"]
include ["oa1"]
exclude ["oa2"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewCreateProhibitionStmtVisitor(visitorCtx).VisitCreateProhibitionStatement(adminCtx.CreateProhibitionStatement().(*pmlantlr.CreateProhibitionStatementContext))
			return err
		}, "expected expression type string, got []string")

		assertCompilationError(t, `
create conj node prohibition "test"
deny "u1"
arset "read"
include ["oa1"]
exclude ["oa2"]`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewCreateProhibitionStmtVisitor(visitorCtx).VisitCreateProhibitionStatement(adminCtx.CreateProhibitionStatement().(*pmlantlr.CreateProhibitionStatementContext))
			return err
		}, "expected expression type []string, got string")
	})
}

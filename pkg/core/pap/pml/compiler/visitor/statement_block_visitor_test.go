package visitor

import (
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
)

func TestStatementBlockVisitorMultipleStatementErrors(t *testing.T) {
	ctx := parseStatementBlock(t, `
{
    badOp1()
    badOp2()
}
`)
	visitorCtx := newVisitorContextWithScope(newCompileScopeForVisitorTests(t))

	_, err := NewStatementBlockVisitor(visitorCtx, typepkg.STRING_TYPE, true).VisitStatementBlock(ctx)
	if err == nil {
		t.Fatal("VisitStatementBlock() error = nil, want compilation error")
	}

	compilationErr, ok := err.(*pmlexception.PMLCompilationRuntimeException)
	if !ok {
		t.Fatalf("VisitStatementBlock() error type = %T, want *PMLCompilationRuntimeException", err)
	}
	if got := len(compilationErr.Errors()); got != 2 {
		t.Fatalf("error count = %d, want 2", got)
	}
}

func TestStatementBlockVisitorOperationInBlockOK(t *testing.T) {
	ctx := parseStatementBlock(t, `
{
    adminop f1() {}
}
`)
	visitorCtx := newVisitorContextWithScope(newCompileScopeForVisitorTests(t))

	if _, err := NewStatementBlockVisitor(visitorCtx, typepkg.STRING_TYPE, true).VisitStatementBlock(ctx); err != nil {
		t.Fatalf("VisitStatementBlock() error = %v", err)
	}
}

func parseStatementBlock(t *testing.T, input string) *pmlantlr.StatementBlockContext {
	t.Helper()

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	ctx := parser.StatementBlock()
	return ctx.(*pmlantlr.StatementBlockContext)
}

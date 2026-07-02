package visitor

import (
	"strings"
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
)

func newVisitorContext(t *testing.T) *pmlcontext.VisitorContext {
	t.Helper()

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}

	return pmlcontext.NewVisitorContext(compileScope)
}

func parseStatement(t *testing.T, input string) *pmlantlr.StatementContext {
	t.Helper()

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	stmt := parser.Statement()
	return stmt.(*pmlantlr.StatementContext)
}

func assertCompilationError(t *testing.T, input string, compile func(*pmlcontext.VisitorContext, *pmlantlr.StatementContext) error, want ...string) {
	t.Helper()

	visitorCtx := newVisitorContext(t)
	stmtCtx := parseStatement(t, input)
	err := compile(visitorCtx, stmtCtx)
	if err == nil {
		t.Fatalf("compile(%q) error = nil, want %q", strings.TrimSpace(input), want)
	}
	for _, expected := range want {
		if !strings.Contains(err.Error(), expected) {
			t.Fatalf("compile(%q) error = %v, want substring %q", strings.TrimSpace(input), err, expected)
		}
	}
}

func newVisitorContextWithScope(compileScope *pmlscope.CompileScope) *pmlcontext.VisitorContext {
	return pmlcontext.NewVisitorContext(compileScope)
}

func assertCompilationErrorWithContext(t *testing.T, visitorCtx *pmlcontext.VisitorContext, input string, compile func(*pmlcontext.VisitorContext, *pmlantlr.StatementContext) error, wantCount int, want ...string) {
	t.Helper()

	stmtCtx := parseStatement(t, input)
	err := compile(visitorCtx, stmtCtx)
	if err == nil {
		t.Fatalf("compile(%q) error = nil, want %q", strings.TrimSpace(input), want)
	}

	compilationErr, ok := err.(*pmlexception.PMLCompilationRuntimeException)
	if !ok {
		t.Fatalf("compile(%q) error type = %T, want *PMLCompilationRuntimeException", strings.TrimSpace(input), err)
	}

	errors := compilationErr.Errors()
	if len(errors) != wantCount {
		t.Fatalf("compile(%q) error count = %d, want %d", strings.TrimSpace(input), len(errors), wantCount)
	}
	if len(want) != wantCount {
		t.Fatalf("test setup error: wantCount=%d but got %d expected messages", wantCount, len(want))
	}

	for i, expected := range want {
		if errors[i].ErrorMessage() != expected {
			t.Fatalf("compile(%q) error[%d] = %q, want %q", strings.TrimSpace(input), i, errors[i].ErrorMessage(), expected)
		}
	}
}

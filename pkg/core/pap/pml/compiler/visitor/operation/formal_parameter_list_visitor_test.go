package operation

import (
	"testing"

	antlr4 "github.com/antlr4-go/antlr/v4"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
)

func TestFormalParameterListVisitorOperationFormalParameterList(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}

	ctx := parseOperationFormalParamList(t, `@Node string a, string b`)
	params, err := NewFormalParameterListVisitor(pmlcontext.NewVisitorContext(compileScope)).VisitOperationFormalParamList(ctx)
	if err != nil {
		t.Fatalf("VisitOperationFormalParamList() error = %v", err)
	}

	if len(params) != 2 {
		t.Fatalf("VisitOperationFormalParamList() len = %d, want 2", len(params))
	}
	if !params[0].IsNode() || params[0].Name() != "a" || params[0].Type().Name() != "string" {
		t.Fatalf("param[0] = %#v, want node string a", params[0])
	}
	if params[1].IsNode() || params[1].Name() != "b" || params[1].Type().Name() != "string" {
		t.Fatalf("param[1] = %#v, want plain string b", params[1])
	}
}

func TestFormalParameterListVisitorNodeParamTypesAndErrors(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}

	visitor := NewFormalParameterListVisitor(pmlcontext.NewVisitorContext(compileScope))
	params, err := visitor.VisitOperationFormalParamList(parseOperationFormalParamList(t, `@Node int64 a, @Node []int64 b, @Node string c, @Node []string d`))
	if err != nil {
		t.Fatalf("VisitOperationFormalParamList() error = %v", err)
	}

	if len(params) != 4 {
		t.Fatalf("VisitOperationFormalParamList() len = %d, want 4", len(params))
	}
	if got := []bool{params[0].IsNode(), params[1].IsNode(), params[2].IsNode(), params[3].IsNode()}; !(got[0] && got[1] && got[2] && got[3]) {
		t.Fatalf("expected all node params, got %v", got)
	}
	if params[0].Type().Name() != "long" || params[1].Type().Name() != "list[long]" || params[2].Type().Name() != "string" || params[3].Type().Name() != "list[string]" {
		t.Fatalf("unexpected node param types = %q, %q, %q, %q", params[0].Type().Name(), params[1].Type().Name(), params[2].Type().Name(), params[3].Type().Name())
	}

	_, err = visitor.VisitOperationFormalParamList(parseOperationFormalParamList(t, `@Node bool a, @Node bool b`))
	if err == nil {
		t.Fatal("VisitOperationFormalParamList() error = nil, want invalid @Node type error")
	}
	compileErr, ok := err.(*pmlexception.PMLCompilationRuntimeException)
	if !ok {
		t.Fatalf("VisitOperationFormalParamList() error = %T, want *PMLCompilationRuntimeException", err)
	}
	if len(compileErr.Errors()) != 2 {
		t.Fatalf("VisitOperationFormalParamList() errors len = %d, want 2", len(compileErr.Errors()))
	}
	if compileErr.Errors()[0].ErrorMessage() != "@Node annotation cannot be applied to type bool" {
		t.Fatalf("first error = %q, want invalid node type message", compileErr.Errors()[0].ErrorMessage())
	}
}

func parseOperationFormalParamList(t *testing.T, input string) *pmlantlr.OperationFormalParamListContext {
	t.Helper()

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	ctx := parser.OperationFormalParamList()

	typed, ok := ctx.(*pmlantlr.OperationFormalParamListContext)
	if !ok {
		t.Fatalf("OperationFormalParamList() type = %T", ctx)
	}
	return typed
}

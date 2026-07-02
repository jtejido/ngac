package context

import (
	"github.com/antlr4-go/antlr/v4"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
)

type SyntaxErrorHandler interface {
	Errors() []compilererror.CompileError
}

type VisitorContext struct {
	tokens          *antlr.CommonTokenStream
	scope           pmlscope.Scope[compiler.Variable, pmloperation.PMLOperationSignature]
	errorLog        *compilererror.ErrorLog
	pmlErrorHandler SyntaxErrorHandler
}

func NewVisitorContext(scope *pmlscope.CompileScope) *VisitorContext {
	return &VisitorContext{
		scope:    scope,
		errorLog: compilererror.NewErrorLog(),
	}
}

func NewVisitorContextFull(tokens *antlr.CommonTokenStream, scope pmlscope.Scope[compiler.Variable, pmloperation.PMLOperationSignature], errorLog *compilererror.ErrorLog, pmlErrorHandler SyntaxErrorHandler) *VisitorContext {
	return &VisitorContext{
		tokens:          tokens,
		scope:           scope,
		errorLog:        errorLog,
		pmlErrorHandler: pmlErrorHandler,
	}
}

func (c *VisitorContext) Tokens() *antlr.CommonTokenStream {
	return c.tokens
}

func (c *VisitorContext) Scope() pmlscope.Scope[compiler.Variable, pmloperation.PMLOperationSignature] {
	return c.scope
}

func (c *VisitorContext) ErrorLog() *compilererror.ErrorLog {
	return c.errorLog
}

func (c *VisitorContext) PMLErrorHandler() SyntaxErrorHandler {
	return c.pmlErrorHandler
}

func (c *VisitorContext) Copy() *VisitorContext {
	return &VisitorContext{
		tokens:          c.tokens,
		scope:           c.scope.Copy(),
		errorLog:        c.errorLog,
		pmlErrorHandler: c.pmlErrorHandler,
	}
}

func (c *VisitorContext) CopyFunctionsAndQueriesOnly() *VisitorContext {
	return &VisitorContext{
		tokens:          c.tokens,
		scope:           c.scope.CopyFunctionsAndQueriesOnly(),
		errorLog:        c.errorLog,
		pmlErrorHandler: c.pmlErrorHandler,
	}
}

func (c *VisitorContext) CopyFunctionsOnly() *VisitorContext {
	return &VisitorContext{
		tokens:          c.tokens,
		scope:           c.scope.CopyFunctionsOnly(),
		errorLog:        c.errorLog,
		pmlErrorHandler: c.pmlErrorHandler,
	}
}

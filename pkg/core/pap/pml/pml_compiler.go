package pml

import (
	"errors"

	antlr4 "github.com/antlr4-go/antlr/v4"
	"github.com/jtejido/ngac/pkg/core/pap"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	compilerpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/scope"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type PMLCompiler struct{}

func NewPMLCompiler() PMLCompiler {
	return PMLCompiler{}
}

func (c PMLCompiler) CompilePML(p *pap.PAP, input string) ([]statement.PMLStatement, error) {
	compileScope, err := scope.NewCompileScope(p)
	if err != nil {
		return nil, err
	}
	return c.compilePMLWithScope(compileScope, input)
}

func (c PMLCompiler) CompilePMLWithScope(p *pap.PAP, compileScope *scope.CompileScope, input string) ([]statement.PMLStatement, error) {
	_ = p
	return c.compilePMLWithScope(compileScope, input)
}

func (c PMLCompiler) compilePMLWithScope(compileScope *scope.CompileScope, input string) ([]statement.PMLStatement, error) {
	errorHandler := NewPMLErrorHandler()

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(errorHandler)

	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	parser.RemoveErrorListeners()
	parser.AddErrorListener(errorHandler)

	errorLog := compilererror.NewErrorLog()
	visitorCtx := pmlcontext.NewVisitorContextFull(tokens, compileScope, errorLog, errorHandler)
	pmlCtx := parser.Pml()

	if len(errorHandler.Errors()) > 0 {
		return nil, pmlexception.NewPMLCompilationException(errorHandler.Errors())
	}

	compiled, err := visitor.NewPMLVisitor(visitorCtx).VisitPml(pmlCtx.(*pmlantlr.PmlContext))
	if err != nil {
		var runtimeErr *pmlexception.PMLCompilationRuntimeException
		if errors.As(err, &runtimeErr) {
			return nil, pmlexception.NewPMLCompilationException(runtimeErr.Errors())
		}

		if isScopeCompilationError(err) {
			return nil, pmlexception.NewPMLCompilationException([]compilererror.CompileError{
				compilererror.NewCompileError(compilerpkg.NewPosition(0, 0, 0), err.Error()),
			})
		}

		return nil, err
	}

	if len(errorLog.Errors()) > 0 {
		return nil, pmlexception.NewPMLCompilationException(errorLog.Errors())
	}

	return compiled, nil
}

func isScopeCompilationError(err error) bool {
	var unknownVarErr *scope.UnknownVariableInScopeException
	if errors.As(err, &unknownVarErr) {
		return true
	}

	var unknownOpErr *scope.UnknownOperationInScopeException
	if errors.As(err, &unknownOpErr) {
		return true
	}

	var variableDefinedErr *scope.VariableAlreadyDefinedInScopeException
	if errors.As(err, &variableDefinedErr) {
		return true
	}

	var operationDefinedErr *scope.OperationAlreadyDefinedInScopeException
	if errors.As(err, &operationDefinedErr) {
		return true
	}

	return false
}

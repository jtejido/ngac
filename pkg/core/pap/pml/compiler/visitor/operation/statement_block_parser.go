package operation

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

func ParseBasicStatementBlock(visitorCtx *pmlcontext.VisitorContext, ctx *pmlantlr.BasicStatementBlockContext, returnType typepkg.Type, formalArgs []param.FormalParameter, allowQueryOps bool) (statement.PMLStatementBlock, error) {
	localVisitorCtx := initLocalVisitorCtx(visitorCtx, formalArgs)
	if VisitBasicStatementBlockHook == nil {
		return statement.PMLStatementBlock{}, pmlexception.NewPMLCompilationRuntimeException("basic statement block hook not configured")
	}
	stmts, allPathsReturned, err := VisitBasicStatementBlockHook(localVisitorCtx, ctx, returnType, allowQueryOps)
	if err != nil {
		return statement.PMLStatementBlock{}, err
	}
	if !allPathsReturned && !returnType.Equals(typepkg.VOID_TYPE) {
		return statement.PMLStatementBlock{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "not all conditional paths return")
	}
	return stmts, nil
}

func ParseOnStatementBlock(visitorCtx *pmlcontext.VisitorContext, ctx *pmlantlr.OnPatternBlockContext, returnType typepkg.Type, formalArgs []param.FormalParameter) (statement.PMLStatementBlock, error) {
	localVisitorCtx := initLocalVisitorCtx(visitorCtx, formalArgs)
	if VisitOnPatternBlockHook == nil {
		return statement.PMLStatementBlock{}, pmlexception.NewPMLCompilationRuntimeException("on-pattern block hook not configured")
	}
	stmts, allPathsReturned, err := VisitOnPatternBlockHook(localVisitorCtx, ctx, returnType)
	if err != nil {
		return statement.PMLStatementBlock{}, err
	}
	if !allPathsReturned && !returnType.Equals(typepkg.VOID_TYPE) {
		return statement.PMLStatementBlock{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "not all conditional paths return")
	}
	return stmts, nil
}

func ParseStatementBlock(visitorCtx *pmlcontext.VisitorContext, ctx *pmlantlr.StatementBlockContext, returnType typepkg.Type, formalArgs []param.FormalParameter) (statement.PMLStatementBlock, error) {
	localVisitorCtx := initLocalVisitorCtx(visitorCtx, formalArgs)
	if VisitStatementBlockHook == nil {
		return statement.PMLStatementBlock{}, pmlexception.NewPMLCompilationRuntimeException("statement block hook not configured")
	}
	stmts, allPathsReturned, err := VisitStatementBlockHook(localVisitorCtx, ctx, returnType)
	if err != nil {
		return statement.PMLStatementBlock{}, err
	}
	if !allPathsReturned && !returnType.Equals(typepkg.VOID_TYPE) {
		return statement.PMLStatementBlock{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "not all conditional paths return")
	}
	return stmts, nil
}

func initLocalVisitorCtx(visitorCtx *pmlcontext.VisitorContext, formalArgs []param.FormalParameter) *pmlcontext.VisitorContext {
	localVisitorCtx := visitorCtx.Copy()
	localVisitorCtx.Scope().SetVariables(map[string]compiler.Variable{})
	for _, formalArg := range formalArgs {
		localVisitorCtx.Scope().UpdateVariable(formalArg.Name(), compiler.NewVariable(formalArg.Name(), formalArg.Type(), false))
	}
	return localVisitorCtx
}

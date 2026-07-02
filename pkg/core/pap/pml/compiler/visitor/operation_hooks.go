package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	operationvisitor "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

func init() {
	operationvisitor.CompileExpressionExpectedHook = CompileExpressionExpected
	operationvisitor.VisitBasicStatementBlockHook = func(visitorCtx *pmlcontext.VisitorContext, ctx *pmlantlr.BasicStatementBlockContext, returnType typepkg.Type, allowQueryOps bool) (statement.PMLStatementBlock, bool, error) {
		result, err := NewStatementBlockVisitor(visitorCtx, returnType, allowQueryOps).VisitBasicStatementBlock(ctx)
		if err != nil {
			return statement.PMLStatementBlock{}, false, err
		}
		return result.Statements(), result.AllPathsReturned(), nil
	}
	operationvisitor.VisitOnPatternBlockHook = func(visitorCtx *pmlcontext.VisitorContext, ctx *pmlantlr.OnPatternBlockContext, returnType typepkg.Type) (statement.PMLStatementBlock, bool, error) {
		result, err := NewStatementBlockVisitor(visitorCtx, returnType, true).VisitOnPatternBlock(ctx)
		if err != nil {
			return statement.PMLStatementBlock{}, false, err
		}
		return result.Statements(), result.AllPathsReturned(), nil
	}
	operationvisitor.VisitStatementBlockHook = func(visitorCtx *pmlcontext.VisitorContext, ctx *pmlantlr.StatementBlockContext, returnType typepkg.Type) (statement.PMLStatementBlock, bool, error) {
		result, err := NewStatementBlockVisitor(visitorCtx, returnType, true).VisitStatementBlock(ctx)
		if err != nil {
			return statement.PMLStatementBlock{}, false, err
		}
		return result.Statements(), result.AllPathsReturned(), nil
	}
}

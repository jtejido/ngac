package operation

import (
	"fmt"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type RequireStatementVisitor struct {
	visitorCtx *pmlcontext.VisitorContext
}

func NewRequireStatementVisitor(visitorCtx *pmlcontext.VisitorContext) RequireStatementVisitor {
	return RequireStatementVisitor{visitorCtx: visitorCtx}
}

func (v RequireStatementVisitor) VisitRequireStatement(ctx *pmlantlr.RequireStatementContext) (statementoperation.RequireStatement, error) {
	if CompileExpressionExpectedHook == nil {
		return statementoperation.RequireStatement{}, fmt.Errorf("compile expression hook not configured")
	}

	arExpr, err := CompileExpressionExpectedHook(v.visitorCtx, ctx.GetAr(), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.RequireStatement{}, err
	}
	targetExpr, err := CompileExpressionExpectedHook(v.visitorCtx, ctx.GetTarget(), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.RequireStatement{}, err
	}
	return statementoperation.NewRequireStatement(arExpr, targetExpr), nil
}

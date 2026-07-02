package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type SetResourceAccessRightsStmtVisitor struct {
	PMLBaseVisitor
}

func NewSetResourceAccessRightsStmtVisitor(visitorCtx *pmlcontext.VisitorContext) SetResourceAccessRightsStmtVisitor {
	return SetResourceAccessRightsStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v SetResourceAccessRightsStmtVisitor) VisitSetResourceAccessRightsStatement(ctx *pmlantlr.SetResourceAccessRightsStatementContext) (statementoperation.SetResourceAccessRightsStatement, error) {
	arsExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetAccessRightsArr(), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.SetResourceAccessRightsStatement{}, err
	}
	return statementoperation.NewSetResourceAccessRightsStatement(arsExpr), nil
}

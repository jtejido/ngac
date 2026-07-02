package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type DeassignStmtVisitor struct {
	PMLBaseVisitor
}

func NewDeassignStmtVisitor(visitorCtx *pmlcontext.VisitorContext) DeassignStmtVisitor {
	return DeassignStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v DeassignStmtVisitor) VisitDeassignStatement(ctx *pmlantlr.DeassignStatementContext) (statementoperation.DeassignStatement, error) {
	ascendantExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetAscendantNode(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.DeassignStatement{}, err
	}
	descendantsExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetDescendantNodes(), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.DeassignStatement{}, err
	}
	return statementoperation.NewDeassignStatement(ascendantExpr, descendantsExpr), nil
}

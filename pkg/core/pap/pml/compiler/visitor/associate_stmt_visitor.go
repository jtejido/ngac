package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type AssociateStmtVisitor struct {
	PMLBaseVisitor
}

func NewAssociateStmtVisitor(visitorCtx *pmlcontext.VisitorContext) AssociateStmtVisitor {
	return AssociateStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v AssociateStmtVisitor) VisitAssociateStatement(ctx *pmlantlr.AssociateStatementContext) (statementoperation.AssociateStatement, error) {
	uaExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetUa(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.AssociateStatement{}, err
	}
	targetExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetTarget(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.AssociateStatement{}, err
	}
	arsetExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetAccessRights(), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.AssociateStatement{}, err
	}
	return statementoperation.NewAssociateStatement(uaExpr, targetExpr, arsetExpr), nil
}

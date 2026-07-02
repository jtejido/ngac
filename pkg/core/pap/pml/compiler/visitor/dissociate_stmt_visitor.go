package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type DissociateStmtVisitor struct {
	PMLBaseVisitor
}

func NewDissociateStmtVisitor(visitorCtx *pmlcontext.VisitorContext) DissociateStmtVisitor {
	return DissociateStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v DissociateStmtVisitor) VisitDissociateStatement(ctx *pmlantlr.DissociateStatementContext) (statementoperation.DissociateStatement, error) {
	uaExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetUa(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.DissociateStatement{}, err
	}
	targetExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetTarget(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.DissociateStatement{}, err
	}
	return statementoperation.NewDissociateStatement(uaExpr, targetExpr), nil
}

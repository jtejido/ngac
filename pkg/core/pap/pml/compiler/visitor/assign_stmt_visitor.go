package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type AssignStmtVisitor struct {
	PMLBaseVisitor
}

func NewAssignStmtVisitor(visitorCtx *pmlcontext.VisitorContext) AssignStmtVisitor {
	return AssignStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v AssignStmtVisitor) VisitAssignStatement(ctx *pmlantlr.AssignStatementContext) (statementoperation.AssignStatement, error) {
	ascendantExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetAscendantNode(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.AssignStatement{}, err
	}
	descendantsExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetDescendantNodes(), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.AssignStatement{}, err
	}
	return statementoperation.NewAssignStatement(ascendantExpr, descendantsExpr), nil
}

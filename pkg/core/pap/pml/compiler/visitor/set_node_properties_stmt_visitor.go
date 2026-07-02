package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type SetNodePropertiesStmtVisitor struct {
	PMLBaseVisitor
}

func NewSetNodePropertiesStmtVisitor(visitorCtx *pmlcontext.VisitorContext) SetNodePropertiesStmtVisitor {
	return SetNodePropertiesStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v SetNodePropertiesStmtVisitor) VisitSetNodePropertiesStatement(ctx *pmlantlr.SetNodePropertiesStatementContext) (statementoperation.SetNodePropertiesStatement, error) {
	nameExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetName(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.SetNodePropertiesStatement{}, err
	}
	propertiesExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetProperties(), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.SetNodePropertiesStatement{}, err
	}
	return statementoperation.NewSetNodePropertiesStatement(nameExpr, propertiesExpr), nil
}

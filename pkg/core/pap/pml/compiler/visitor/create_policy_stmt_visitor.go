package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type CreatePolicyStmtVisitor struct {
	PMLBaseVisitor
}

func NewCreatePolicyStmtVisitor(visitorCtx *pmlcontext.VisitorContext) CreatePolicyStmtVisitor {
	return CreatePolicyStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v CreatePolicyStmtVisitor) VisitCreatePolicyStatement(ctx *pmlantlr.CreatePolicyStatementContext) (statementoperation.CreatePolicyClassStatement, error) {
	nameExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetName(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.CreatePolicyClassStatement{}, err
	}
	return statementoperation.NewCreatePolicyClassStatement(nameExpr), nil
}

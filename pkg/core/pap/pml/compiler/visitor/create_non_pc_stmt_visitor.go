package visitor

import (
	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type CreateNonPCStmtVisitor struct {
	PMLBaseVisitor
}

func NewCreateNonPCStmtVisitor(visitorCtx *pmlcontext.VisitorContext) CreateNonPCStmtVisitor {
	return CreateNonPCStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v CreateNonPCStmtVisitor) VisitCreateNonPCStatement(ctx *pmlantlr.CreateNonPCStatementContext) (statementoperation.CreateNonPCStatement, error) {
	nameExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetName(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.CreateNonPCStatement{}, err
	}
	inExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetIn(), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.CreateNonPCStatement{}, err
	}
	return statementoperation.NewCreateNonPCStatement(nameExpr, parseNonPCNodeType(ctx.NonPCNodeType().(*pmlantlr.NonPCNodeTypeContext)), inExpr), nil
}

func parseNonPCNodeType(ctx *pmlantlr.NonPCNodeTypeContext) commonnode.NodeType {
	switch {
	case ctx.OA() != nil:
		return commonnode.OA
	case ctx.UA() != nil:
		return commonnode.UA
	case ctx.O() != nil:
		return commonnode.O
	default:
		return commonnode.U
	}
}

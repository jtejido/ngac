package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type CreateProhibitionStmtVisitor struct {
	PMLBaseVisitor
}

func NewCreateProhibitionStmtVisitor(visitorCtx *pmlcontext.VisitorContext) CreateProhibitionStmtVisitor {
	return CreateProhibitionStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v CreateProhibitionStmtVisitor) VisitCreateProhibitionStatement(ctx *pmlantlr.CreateProhibitionStatementContext) (statementoperation.CreateProhibitionStatement, error) {
	nameExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetName(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.CreateProhibitionStatement{}, err
	}
	nodeExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetNode(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.CreateProhibitionStatement{}, err
	}
	arsetExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetArset(), typepkg.ListOf(typepkg.STRING_TYPE))
	if err != nil {
		return statementoperation.CreateProhibitionStatement{}, err
	}

	var inclusionSetExpr expression.Expression = literalexpr.NewArrayLiteralExpression(nil, typepkg.STRING_TYPE)
	if ctx.GetInclusionSet() != nil {
		inclusionSetExpr, err = CompileExpressionExpected(v.visitorCtx, ctx.GetInclusionSet(), typepkg.ListOf(typepkg.STRING_TYPE))
		if err != nil {
			return statementoperation.CreateProhibitionStatement{}, err
		}
	}

	var exclusionSetExpr expression.Expression = literalexpr.NewArrayLiteralExpression(nil, typepkg.STRING_TYPE)
	if ctx.GetExclusionSet() != nil {
		exclusionSetExpr, err = CompileExpressionExpected(v.visitorCtx, ctx.GetExclusionSet(), typepkg.ListOf(typepkg.STRING_TYPE))
		if err != nil {
			return statementoperation.CreateProhibitionStatement{}, err
		}
	}

	isConjunctive := ctx.GetType_().GetTokenType() == pmlantlr.PMLParserCONJ
	isProcessProhibition := ctx.GetEntity().GetTokenType() == pmlantlr.PMLParserPROCESS
	if isProcessProhibition {
		processExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetProcess(), typepkg.STRING_TYPE)
		if err != nil {
			return statementoperation.CreateProhibitionStatement{}, err
		}
		return statementoperation.NewProcessProhibitionStatement(nameExpr, nodeExpr, processExpr, arsetExpr, inclusionSetExpr, exclusionSetExpr, isConjunctive), nil
	}

	return statementoperation.NewNodeProhibitionStatement(nameExpr, nodeExpr, arsetExpr, inclusionSetExpr, exclusionSetExpr, isConjunctive), nil
}

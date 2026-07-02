package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type DeleteStmtVisitor struct {
	PMLBaseVisitor
}

func NewDeleteStmtVisitor(visitorCtx *pmlcontext.VisitorContext) DeleteStmtVisitor {
	return DeleteStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v DeleteStmtVisitor) VisitDeleteStatement(ctx *pmlantlr.DeleteStatementContext) (statement.PMLStatement, error) {
	nameExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.STRING_TYPE)
	if err != nil {
		return nil, err
	}
	ifExists := ctx.IF_EXISTS() != nil

	switch ctx.DeleteType().(type) {
	case *pmlantlr.DeleteNodeContext:
		stmt := statementoperation.NewDeleteNodeStatement(nameExpr, ifExists)
		return stmt, nil
	case *pmlantlr.DeleteProhibitionContext:
		stmt := statementoperation.NewDeleteProhibitionStatement(nameExpr, ifExists)
		return stmt, nil
	case *pmlantlr.DeleteObligationContext:
		stmt := statementoperation.NewDeleteObligationStatement(nameExpr, ifExists)
		return stmt, nil
	case *pmlantlr.DeleteOperationContext:
		stmt := statementoperation.NewDeleteOperationStatement(nameExpr, ifExists)
		return stmt, nil
	default:
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "unsupported delete type")
	}
}

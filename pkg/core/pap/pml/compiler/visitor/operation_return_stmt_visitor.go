package visitor

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

type OperationReturnStmtVisitor struct {
	PMLBaseVisitor
}

func NewOperationReturnStmtVisitor(visitorCtx *pmlcontext.VisitorContext) OperationReturnStmtVisitor {
	return OperationReturnStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v OperationReturnStmtVisitor) VisitReturnStatement(ctx *pmlantlr.ReturnStatementContext) (*basic.ReturnStatement, error) {
	if ctx.Expression() == nil {
		stmt := basic.NewReturnStatement(nil)
		return &stmt, nil
	}
	expr, err := CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}
	stmt := basic.NewReturnStatement(expr)
	return &stmt, nil
}

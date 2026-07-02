package visitor

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type OperationInvokeStmtVisitor struct {
	PMLBaseVisitor
}

func NewOperationInvokeStmtVisitor(visitorCtx *pmlcontext.VisitorContext) OperationInvokeStmtVisitor {
	return OperationInvokeStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v OperationInvokeStmtVisitor) VisitOperationInvokeStatement(ctx *pmlantlr.OperationInvokeStatementContext) (statement.PMLStatement, error) {
	expr, err := CompileOperationInvoke(v.visitorCtx, ctx.OperationInvoke().(*pmlantlr.OperationInvokeContext), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}
	return operationInvokeStatement{expr: expr}, nil
}

type operationInvokeStatement struct {
	expr expression.Expression
}

func (s operationInvokeStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx, ok := ctx.(*pmlcontext.ExecutionContext)
	if !ok {
		return nil, fmt.Errorf("invalid execution context %T", ctx)
	}
	papInstance, ok := papValue.(pap.Runtime)
	if !ok {
		return nil, fmt.Errorf("invalid pap %T", papValue)
	}
	return s.expr.Execute(execCtx, papInstance)
}

func (s operationInvokeStatement) ToFormattedString(indentLevel int) string {
	return s.expr.ToFormattedString(indentLevel)
}

func (s operationInvokeStatement) String() string {
	return s.expr.String()
}

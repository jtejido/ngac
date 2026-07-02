package visitor

import (
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

type ContinueStmtVisitor struct {
	PMLBaseVisitor
}

func NewContinueStmtVisitor(visitorCtx *pmlcontext.VisitorContext) ContinueStmtVisitor {
	return ContinueStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v ContinueStmtVisitor) VisitContinueStatement(ctx *pmlantlr.ContinueStatementContext) (*basic.ContinueStatement, error) {
	if !inForeach(ctx) {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "continue statement not in foreach")
	}
	stmt := basic.ContinueStatement{}
	return &stmt, nil
}

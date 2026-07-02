package visitor

import (
	antlr4 "github.com/antlr4-go/antlr/v4"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

type BreakStmtVisitor struct {
	PMLBaseVisitor
}

func NewBreakStmtVisitor(visitorCtx *pmlcontext.VisitorContext) BreakStmtVisitor {
	return BreakStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v BreakStmtVisitor) VisitBreakStatement(ctx *pmlantlr.BreakStatementContext) (*basic.BreakStatement, error) {
	if !inForeach(ctx) {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "break statement not in foreach")
	}
	stmt := basic.BreakStatement{}
	return &stmt, nil
}

func inForeach(ctx antlr4.ParserRuleContext) bool {
	switch ctx.(type) {
	case *pmlantlr.ForeachStatementContext:
		return true
	case nil:
		return false
	default:
		parent, _ := ctx.GetParent().(antlr4.ParserRuleContext)
		return inForeach(parent)
	}
}

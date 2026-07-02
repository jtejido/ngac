package visitor

import (
	antlr4 "github.com/antlr4-go/antlr/v4"
	"github.com/jtejido/ngac/pkg/core/pap/pml/context"
)

type PMLBaseVisitor struct {
	visitorCtx *context.VisitorContext
}

func NewPMLBaseVisitor(visitorCtx *context.VisitorContext) PMLBaseVisitor {
	return PMLBaseVisitor{visitorCtx: visitorCtx}
}

func (v PMLBaseVisitor) VisitorContext() *context.VisitorContext {
	return v.visitorCtx
}

func (v PMLBaseVisitor) LogError(ctx antlr4.ParserRuleContext, msg string) {
	v.visitorCtx.ErrorLog().AddError(ctx, msg)
}

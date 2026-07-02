package visitor

import (
	antlr4 "github.com/antlr4-go/antlr/v4"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type PMLVisitor struct {
	PMLBaseVisitor
}

func NewPMLVisitor(visitorCtx *pmlcontext.VisitorContext) PMLVisitor {
	return PMLVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v PMLVisitor) VisitPml(ctx *pmlantlr.PmlContext) ([]statement.PMLStatement, error) {
	predeclareStatementOperations(v.visitorCtx, ctx.AllStatement())
	statements := make([]statement.PMLStatement, 0, len(ctx.AllStatement()))
	var errs []compilererror.CompileError
	statementVisitor := NewStatementVisitor(v.visitorCtx)
	for _, stmtCtx := range ctx.AllStatement() {
		stmt, err := statementVisitor.VisitStatement(stmtCtx.(*pmlantlr.StatementContext))
		if err != nil {
			if compileErr, ok := err.(*pmlexception.PMLCompilationRuntimeException); ok {
				errs = append(errs, compileErr.Errors()...)
			} else {
				errs = append(errs, compilererror.FromParserRuleContext(stmtCtx.(antlr4.ParserRuleContext), err.Error()))
			}
			continue
		}
		statements = append(statements, stmt)
	}
	if len(errs) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(errs)
	}
	return statements, nil
}

package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

type IfStmtVisitor struct {
	PMLBaseVisitor
}

func NewIfStmtVisitor(visitorCtx *pmlcontext.VisitorContext) IfStmtVisitor {
	return IfStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v IfStmtVisitor) VisitIfStatement(ctx *pmlantlr.IfStatementContext) (statement.PMLStatement, error) {
	var errs []compilererror.CompileError

	localCtx := v.visitorCtx.Copy()
	condition, err := CompileExpressionExpected(localCtx, ctx.GetCondition(), typepkg.BOOLEAN_TYPE)
	if err != nil {
		return nil, err
	}

	blockStmts, blockErrs := compileStatementBlock(localCtx, ctx.StatementBlock())
	errs = append(errs, blockErrs...)
	v.visitorCtx.Scope().OverwriteFromScope(localCtx.Scope())
	ifBlock := basic.NewConditionalBlock(condition, statement.NewPMLStatementBlockFromSlice(blockStmts))

	elseIfs := make([]basic.ConditionalBlock, 0, len(ctx.AllElseIfStatement()))
	for _, elseIfCtx := range ctx.AllElseIfStatement() {
		typed := elseIfCtx.(*pmlantlr.ElseIfStatementContext)
		localCtx = v.visitorCtx.Copy()
		cond, cerr := CompileExpressionExpected(localCtx, typed.GetCondition(), typepkg.BOOLEAN_TYPE)
		if cerr != nil {
			if compileErr, ok := cerr.(*pmlexception.PMLCompilationRuntimeException); ok {
				errs = append(errs, compileErr.Errors()...)
			} else {
				errs = append(errs, compilererror.FromParserRuleContext(typed, cerr.Error()))
			}
			continue
		}
		stmts, localErrs := compileStatementBlock(localCtx, typed.StatementBlock())
		errs = append(errs, localErrs...)
		v.visitorCtx.Scope().OverwriteFromScope(localCtx.Scope())
		elseIfs = append(elseIfs, basic.NewConditionalBlock(cond, statement.NewPMLStatementBlockFromSlice(stmts)))
	}

	elseBlock := statement.NewPMLStatementBlock()
	if ctx.ElseStatement() != nil {
		localCtx = v.visitorCtx.Copy()
		stmts, localErrs := compileStatementBlock(localCtx, ctx.ElseStatement().(*pmlantlr.ElseStatementContext).StatementBlock())
		errs = append(errs, localErrs...)
		v.visitorCtx.Scope().OverwriteFromScope(localCtx.Scope())
		elseBlock = statement.NewPMLStatementBlockFromSlice(stmts)
	}

	if len(errs) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(errs)
	}
	stmt := basic.NewIfStatement(ifBlock, elseIfs, elseBlock)
	return stmt, nil
}

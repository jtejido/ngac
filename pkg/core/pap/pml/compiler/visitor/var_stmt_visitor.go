package visitor

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

type VarStmtVisitor struct {
	PMLBaseVisitor
}

func NewVarStmtVisitor(visitorCtx *pmlcontext.VisitorContext) VarStmtVisitor {
	return VarStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v VarStmtVisitor) VisitVarDeclaration(ctx *pmlantlr.VarDeclarationContext) (statement.PMLStatement, error) {
	decls := make([]basic.VariableDeclaration, 0, len(ctx.AllVarSpec()))
	var errs []compilererror.CompileError
	for _, specCtx := range ctx.AllVarSpec() {
		varSpec := specCtx.(*pmlantlr.VarSpecContext)
		varName := varSpec.ID().GetText()
		expr, err := CompileExpressionExpected(v.visitorCtx, varSpec.Expression(), typepkg.ANY_TYPE)
		if err != nil {
			if compileErr, ok := err.(*pmlexception.PMLCompilationRuntimeException); ok {
				errs = append(errs, compileErr.Errors()...)
			} else {
				errs = append(errs, compilererror.FromParserRuleContext(varSpec, err.Error()))
			}
			continue
		}
		if err := v.visitorCtx.Scope().AddVariable(varName, compiler.NewVariable(varName, expr.Type(), false)); err != nil {
			errs = append(errs, compilererror.FromParserRuleContext(varSpec, err.Error()))
			continue
		}
		decls = append(decls, basic.NewVariableDeclaration(varName, expr))
	}
	if len(errs) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(errs)
	}
	stmt := basic.NewVariableDeclarationStatement(decls)
	return stmt, nil
}

func (v VarStmtVisitor) VisitShortDeclaration(ctx *pmlantlr.ShortDeclarationContext) (statement.PMLStatement, error) {
	varName := ctx.ID().GetText()
	expr, err := CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}
	if v.visitorCtx.Scope().VariableExists(varName) {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "variable "+varName+" already exists")
	}
	if err := v.visitorCtx.Scope().AddVariable(varName, compiler.NewVariable(varName, expr.Type(), false)); err != nil {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
	}
	stmt := basic.NewShortDeclarationStatement(varName, expr)
	return stmt, nil
}

func (v VarStmtVisitor) VisitVariableAssignmentStatement(ctx *pmlantlr.VariableAssignmentStatementContext) (statement.PMLStatement, error) {
	varName := ctx.ID().GetText()
	expr, err := CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}
	variable, err := v.visitorCtx.Scope().GetVariable(varName)
	if err != nil {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
	}
	if variable.IsConst() {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "cannot reassign const variable")
	}
	v.visitorCtx.Scope().UpdateVariable(varName, compiler.NewVariable(varName, expr.Type(), false))
	stmt := basic.NewVariableAssignmentStatement(varName, ctx.PLUS() != nil, expr)
	return stmt, nil
}

package visitor

import (
	antlr4 "github.com/antlr4-go/antlr/v4"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

type ForeachStmtVisitor struct {
	PMLBaseVisitor
}

func NewForeachStmtVisitor(visitorCtx *pmlcontext.VisitorContext) ForeachStmtVisitor {
	return ForeachStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v ForeachStmtVisitor) VisitForeachStatement(ctx *pmlantlr.ForeachStatementContext) (*basic.ForeachStatement, error) {
	isMapFor := ctx.GetValue() != nil

	var (
		iter      expression.Expression
		keyType   typepkg.Type
		valueType typepkg.Type
		err       error
	)

	if isMapFor {
		iter, err = CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.MapOf(typepkg.ANY_TYPE, typepkg.ANY_TYPE))
		if err != nil {
			return nil, err
		}
		actualMapType := iter.Type().(typepkg.MapType)
		keyType = actualMapType.KeyType()
		valueType = actualMapType.ValueType()
	} else {
		iter, err = CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.ListOf(typepkg.ANY_TYPE))
		if err != nil {
			return nil, err
		}
		actualListType := iter.Type().(typepkg.ListType)
		keyType = actualListType.ElementType()
	}

	varName := ctx.GetKey().GetText()
	var valueVarName string
	if isMapFor {
		valueVarName = ctx.GetValue().GetText()
	}

	localCtx := v.visitorCtx.Copy()
	if err := localCtx.Scope().AddVariable(varName, compiler.NewVariable(varName, keyType, false)); err != nil {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
	}
	if valueType != nil {
		if err := localCtx.Scope().AddVariable(valueVarName, compiler.NewVariable(valueVarName, valueType, false)); err != nil {
			return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
		}
	}

	block := make([]statement.PMLStatement, 0)
	var bodyErrs []compilererror.CompileError
	for _, stmtCtx := range ctx.StatementBlock().(*pmlantlr.StatementBlockContext).AllStatement() {
		stmt, err := NewStatementVisitor(localCtx).VisitStatement(stmtCtx.(*pmlantlr.StatementContext))
		if err != nil {
			if compileErr, ok := err.(*pmlexception.PMLCompilationRuntimeException); ok {
				bodyErrs = append(bodyErrs, compileErr.Errors()...)
			} else {
				bodyErrs = append(bodyErrs, compilererror.FromParserRuleContext(stmtCtx.(antlr4.ParserRuleContext), err.Error()))
			}
			continue
		}
		block = append(block, stmt)
		v.visitorCtx.Scope().OverwriteFromScope(localCtx.Scope())
	}

	if len(bodyErrs) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(bodyErrs)
	}

	stmt := basic.NewForeachStatement(varName, valueVarName, iter, block)
	return &stmt, nil
}

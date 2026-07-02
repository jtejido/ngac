package operation

import (
	"fmt"

	antlr4 "github.com/antlr4-go/antlr/v4"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	pmltype "github.com/jtejido/ngac/pkg/core/pap/pml/type"
)

type FormalParameterListVisitor struct {
	visitorCtx *pmlcontext.VisitorContext
}

func NewFormalParameterListVisitor(visitorCtx *pmlcontext.VisitorContext) FormalParameterListVisitor {
	return FormalParameterListVisitor{visitorCtx: visitorCtx}
}

func (v FormalParameterListVisitor) VisitOperationFormalParamList(ctx *pmlantlr.OperationFormalParamListContext) ([]param.FormalParameter, error) {
	if ctx == nil {
		return []param.FormalParameter{}, nil
	}

	params := make([]param.FormalParameter, 0, len(ctx.AllOperationFormalParam()))
	seen := map[string]struct{}{}
	errs := []compilererror.CompileError{}

	for _, formalCtx := range ctx.AllOperationFormalParam() {
		typed := formalCtx.(*pmlantlr.OperationFormalParamContext)
		name := typed.ID().GetText()
		if !v.isValidParamName(seen, name, typed, &errs) {
			continue
		}

		resolvedType := pmltype.ResolveFromParserCtx(typed.VariableType())
		required := typed.OPTIONAL_PARAM() == nil

		if typed.NODE_ARG() != nil {
			nodeParam, err := buildNodeFormalParameter(name, resolvedType, required)
			if err != nil {
				errs = append(errs, compilererror.FromParserRuleContext(typed, err.Error()))
				continue
			}
			params = append(params, nodeParam)
		} else {
			params = append(params, param.NewOptionalFormalParameter(name, resolvedType, required))
		}

		seen[name] = struct{}{}
	}

	if len(errs) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(errs)
	}

	return params, nil
}

func (v FormalParameterListVisitor) VisitFormalParamList(ctx *pmlantlr.FormalParamListContext) ([]param.FormalParameter, error) {
	if ctx == nil {
		return []param.FormalParameter{}, nil
	}

	params := make([]param.FormalParameter, 0, len(ctx.AllFormalParam()))
	seen := map[string]struct{}{}
	errs := []compilererror.CompileError{}

	for _, formalCtx := range ctx.AllFormalParam() {
		typed := formalCtx.(*pmlantlr.FormalParamContext)
		name := typed.ID().GetText()
		if !v.isValidParamName(seen, name, typed, &errs) {
			continue
		}

		required := typed.OPTIONAL_PARAM() == nil
		params = append(params, param.NewOptionalFormalParameter(name, pmltype.ResolveFromParserCtx(typed.VariableType()), required))
		seen[name] = struct{}{}
	}

	if len(errs) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(errs)
	}

	return params, nil
}

func (v FormalParameterListVisitor) isValidParamName(seen map[string]struct{}, name string, ctx antlr4.ParserRuleContext, errs *[]compilererror.CompileError) bool {
	if _, ok := seen[name]; ok {
		*errs = append(*errs, compilererror.FromParserRuleContext(ctx, fmt.Sprintf("formal arg '%s' already defined in signature or as a constant", name)))
		return false
	}
	if _, ok := v.visitorCtx.Scope().Constants()[name]; ok {
		*errs = append(*errs, compilererror.FromParserRuleContext(ctx, fmt.Sprintf("formal arg '%s' already defined in signature or as a constant", name)))
		return false
	}
	return true
}

func buildNodeFormalParameter(name string, resolvedType typepkg.Type, required bool) (param.FormalParameter, error) {
	switch {
	case resolvedType.Equals(typepkg.LONG_TYPE):
		return param.NewOptionalNodeIDFormalParameter(name, required).FormalParameter, nil
	case resolvedType.Equals(typepkg.ListOf(typepkg.LONG_TYPE)):
		return param.NewOptionalNodeIDListFormalParameter(name, required).FormalParameter, nil
	case resolvedType.Equals(typepkg.STRING_TYPE):
		return param.NewOptionalNodeNameFormalParameter(name, required).FormalParameter, nil
	case resolvedType.Equals(typepkg.ListOf(typepkg.STRING_TYPE)):
		return param.NewOptionalNodeNameListFormalParameter(name, required).FormalParameter, nil
	default:
		return param.FormalParameter{}, fmt.Errorf("@Node annotation cannot be applied to type %s", pmltype.ToPMLString(resolvedType))
	}
}

package operation

import (
	"fmt"

	antlr4 "github.com/antlr4-go/antlr/v4"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmltype "github.com/jtejido/ngac/pkg/core/pap/pml/type"
)

type OperationSignatureVisitor struct {
	visitorCtx *pmlcontext.VisitorContext
	addToCtx   bool
}

func NewOperationSignatureVisitor(visitorCtx *pmlcontext.VisitorContext, addToCtx bool) OperationSignatureVisitor {
	return OperationSignatureVisitor{
		visitorCtx: visitorCtx,
		addToCtx:   addToCtx,
	}
}

func (v OperationSignatureVisitor) VisitAdminOpSignature(ctx *pmlantlr.AdminOpSignatureContext) (pmloperation.PMLOperationSignature, error) {
	formalParams, err := v.visitOperationFormalParamList(ctx.OperationFormalParamList())
	if err != nil {
		return pmloperation.PMLOperationSignature{}, err
	}
	eventParams, reqCaps, err := v.parseAnnotations(ctx.AllAnnotations(), formalParams)
	if err != nil {
		return pmloperation.PMLOperationSignature{}, err
	}
	signature := pmloperation.NewPMLOperationSignatureWithEvents(
		pmloperation.OperationTypeAdminOp,
		ctx.ID().GetText(),
		parseReturnType(ctx.GetReturnType()),
		formalParams,
		eventParams,
		reqCaps,
	)
	v.addSignatureToCtx(ctx, signature)
	return signature, nil
}

func (v OperationSignatureVisitor) VisitResourceOpSignature(ctx *pmlantlr.ResourceOpSignatureContext) (pmloperation.PMLOperationSignature, error) {
	formalParams, err := v.visitOperationFormalParamList(ctx.OperationFormalParamList())
	if err != nil {
		return pmloperation.PMLOperationSignature{}, err
	}
	eventParams, reqCaps, err := v.parseAnnotations(ctx.AllAnnotations(), formalParams)
	if err != nil {
		return pmloperation.PMLOperationSignature{}, err
	}
	signature := pmloperation.NewPMLOperationSignatureWithEvents(
		pmloperation.OperationTypeResourceOp,
		ctx.ID().GetText(),
		parseReturnType(ctx.GetReturnType()),
		formalParams,
		eventParams,
		reqCaps,
	)
	v.addSignatureToCtx(ctx, signature)
	return signature, nil
}

func (v OperationSignatureVisitor) VisitQueryOpSignature(ctx *pmlantlr.QueryOpSignatureContext) (pmloperation.PMLOperationSignature, error) {
	formalParams, err := v.visitOperationFormalParamList(ctx.OperationFormalParamList())
	if err != nil {
		return pmloperation.PMLOperationSignature{}, err
	}
	eventParams, reqCaps, err := v.parseAnnotations(ctx.AllAnnotations(), formalParams)
	if err != nil {
		return pmloperation.PMLOperationSignature{}, err
	}
	signature := pmloperation.NewPMLOperationSignatureWithEvents(
		pmloperation.OperationTypeQuery,
		ctx.ID().GetText(),
		parseReturnType(ctx.GetReturnType()),
		formalParams,
		eventParams,
		reqCaps,
	)
	v.addSignatureToCtx(ctx, signature)
	return signature, nil
}

func (v OperationSignatureVisitor) VisitRoutineSignature(ctx *pmlantlr.RoutineSignatureContext) (pmloperation.PMLOperationSignature, error) {
	formalParams, err := v.visitFormalParamList(ctx.FormalParamList())
	if err != nil {
		return pmloperation.PMLOperationSignature{}, err
	}
	signature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeRoutine,
		ctx.ID().GetText(),
		parseReturnType(ctx.GetReturnType()),
		formalParams,
		nil,
	)
	v.addSignatureToCtx(ctx, signature)
	return signature, nil
}

func (v OperationSignatureVisitor) VisitFunctionSignature(ctx *pmlantlr.FunctionSignatureContext) (pmloperation.PMLOperationSignature, error) {
	formalParams, err := v.visitFormalParamList(ctx.FormalParamList())
	if err != nil {
		return pmloperation.PMLOperationSignature{}, err
	}
	signature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeFunction,
		ctx.ID().GetText(),
		parseReturnType(ctx.GetReturnType()),
		formalParams,
		nil,
	)
	v.addSignatureToCtx(ctx, signature)
	return signature, nil
}

func (v OperationSignatureVisitor) parseAnnotations(ctxs []pmlantlr.IAnnotationsContext, formalParams []param.FormalParameter) ([]param.FormalParameter, []reqcap.RequiredCapability, error) {
	var eventParams []param.FormalParameter
	reqCaps := make([]reqcap.RequiredCapability, 0)

	for _, annotationCtx := range ctxs {
		switch typed := annotationCtx.(type) {
		case *pmlantlr.EventCtxAnnotationContext:
			if eventParams != nil {
				return nil, nil, pmlexception.NewPMLCompilationRuntimeException("only one @EventCtx annotation allowed")
			}
			parsed, err := v.parseEventParameters(typed, formalParams)
			if err != nil {
				return nil, nil, err
			}
			eventParams = parsed
		case *pmlantlr.ReqCapAnnotationContext:
			reqCap, err := v.parseReqCap(typed.ReqCap().(*pmlantlr.ReqCapContext), formalParams)
			if err != nil {
				return nil, nil, err
			}
			reqCaps = append(reqCaps, reqCap)
		}
	}

	if eventParams == nil {
		eventParams = append([]param.FormalParameter{}, formalParams...)
	}

	return eventParams, reqCaps, nil
}

func (v OperationSignatureVisitor) parseReqCap(ctx *pmlantlr.ReqCapContext, formalParams []param.FormalParameter) (reqcap.RequiredCapability, error) {
	body, err := ParseBasicStatementBlock(v.visitorCtx, ctx.BasicStatementBlock().(*pmlantlr.BasicStatementBlockContext), typepkg.VOID_TYPE, formalParams, true)
	if err != nil {
		return nil, err
	}
	reqCap := pmloperation.NewPMLRequiredCapabilityFunc(body)
	return reqCap, nil
}

func (v OperationSignatureVisitor) parseEventParameters(ctx *pmlantlr.EventCtxAnnotationContext, formalParams []param.FormalParameter) ([]param.FormalParameter, error) {
	if ctx == nil || ctx.EventCtxArgs() == nil {
		return append([]param.FormalParameter{}, formalParams...), nil
	}

	formalByName := map[string]param.FormalParameter{}
	for _, formal := range formalParams {
		formalByName[formal.Name()] = formal
	}

	result := make([]param.FormalParameter, 0, len(ctx.EventCtxArgs().(*pmlantlr.EventCtxArgsContext).AllEventCtxArg()))
	seen := map[string]struct{}{}

	for _, eventArgCtx := range ctx.EventCtxArgs().(*pmlantlr.EventCtxArgsContext).AllEventCtxArg() {
		typed := eventArgCtx.(*pmlantlr.EventCtxArgContext)
		name := typed.ID().GetText()

		if _, ok := seen[name]; ok {
			return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(typed, fmt.Sprintf("duplicate event arg '%s'", name))
		}
		seen[name] = struct{}{}

		if typed.VariableType() != nil {
			if _, ok := formalByName[name]; ok {
				return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(typed, fmt.Sprintf("event arg already defined as formal parameter '%s'", name))
			}

			required := typed.OPTIONAL_PARAM() == nil
			result = append(result, param.NewOptionalFormalParameter(name, pmltype.ResolveFromParserCtx(typed.VariableType()), required))
			continue
		}

		existing, ok := formalByName[name]
		if !ok {
			return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(typed, fmt.Sprintf("event arg '%s' has no type and does not match any formal parameter", name))
		}
		result = append(result, existing)
	}

	return result, nil
}

func (v OperationSignatureVisitor) addSignatureToCtx(ctx antlr4.ParserRuleContext, signature pmloperation.PMLOperationSignature) {
	if !v.addToCtx {
		return
	}
	if err := v.visitorCtx.Scope().AddOperation(signature.Name(), signature); err != nil {
		v.visitorCtx.ErrorLog().AddError(ctx, err.Error())
	}
}

func parseReturnType(ctx pmlantlr.IVariableTypeContext) typepkg.Type {
	if ctx == nil {
		return typepkg.VOID_TYPE
	}
	return pmltype.ResolveFromParserCtx(ctx)
}

func (v OperationSignatureVisitor) visitOperationFormalParamList(ctx pmlantlr.IOperationFormalParamListContext) ([]param.FormalParameter, error) {
	if ctx == nil {
		return []param.FormalParameter{}, nil
	}
	return NewFormalParameterListVisitor(v.visitorCtx).VisitOperationFormalParamList(ctx.(*pmlantlr.OperationFormalParamListContext))
}

func (v OperationSignatureVisitor) visitFormalParamList(ctx pmlantlr.IFormalParamListContext) ([]param.FormalParameter, error) {
	if ctx == nil {
		return []param.FormalParameter{}, nil
	}
	return NewFormalParameterListVisitor(v.visitorCtx).VisitFormalParamList(ctx.(*pmlantlr.FormalParamListContext))
}

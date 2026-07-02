package expression

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
)

type OperationInvokeExpression struct {
	name               string
	actualArgsMap      map[string]Expression
	expectedReturnType typepkg.Type
}

func NewOperationInvokeExpression(name string, actualArgsMap map[string]Expression, expectedReturnType typepkg.Type) OperationInvokeExpression {
	copied := make(map[string]Expression, len(actualArgsMap))
	for k, v := range actualArgsMap {
		copied[k] = v
	}
	return OperationInvokeExpression{
		name:               name,
		actualArgsMap:      copied,
		expectedReturnType: expectedReturnType,
	}
}

func (e OperationInvokeExpression) Name() string { return e.name }

func (e OperationInvokeExpression) ActualArgsMap() map[string]Expression {
	out := make(map[string]Expression, len(e.actualArgsMap))
	for k, v := range e.actualArgsMap {
		out[k] = v
	}
	return out
}

func (e OperationInvokeExpression) Type() typepkg.Type {
	return e.expectedReturnType
}

func (e OperationInvokeExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	funcInvokeCtx, err := ctx.Copy()
	if err != nil {
		return nil, err
	}
	op, err := funcInvokeCtx.Scope().GetOperation(e.name)
	if err != nil {
		return nil, err
	}

	funcReturnType := op.GetReturnType()
	if !funcReturnType.IsCastableTo(e.expectedReturnType) && funcReturnType.Name() != e.expectedReturnType.Name() {
		return nil, fmt.Errorf("expected return type %s but function %s returns %s", e.expectedReturnType.Name(), op.GetName(), funcReturnType.Name())
	}

	actualArgValues, err := e.prepareArgExpressions(funcInvokeCtx, pap, op)
	if err != nil {
		return nil, err
	}

	if pmlOp, ok := op.(pmloperation.PMLOperation); ok {
		parentCtx, err := funcInvokeCtx.CopyWithParentScope()
		if err != nil {
			return nil, err
		}
		pmlOp.SetCtx(parentCtx)
	}

	execResult, err := pap.ExecuteOperation(op, ctx.Author(), actualArgValues)
	if err != nil {
		return nil, err
	}
	actualType := typepkg.ResolveTypeOfObject(execResult)
	if !actualType.IsCastableTo(e.expectedReturnType) && actualType.Name() != e.expectedReturnType.Name() {
		return nil, fmt.Errorf("function return type mismatch: expected %s but got %s", e.expectedReturnType.Name(), actualType.Name())
	}

	return e.expectedReturnType.Cast(execResult)
}

func (e OperationInvokeExpression) prepareArgExpressions(ctx *pmlcontext.ExecutionContext, pap pap.Runtime, op operation.Op) (arg.Args, error) {
	formalParams := op.GetFormalParameters()
	if len(e.actualArgsMap) != len(formalParams) {
		return arg.Args{}, pmlexception.NewPMLExecutionException(e, fmt.Errorf("expected %d args for function %q, got %d", len(formalParams), e.name, len(e.actualArgsMap)))
	}

	values := make(map[param.FormalParameter]any)
	for _, formalParam := range formalParams {
		argExpr, ok := e.actualArgsMap[formalParam.Name()]
		if !ok {
			continue
		}
		argValue, err := argExpr.Execute(ctx, pap)
		if err != nil {
			return arg.Args{}, err
		}
		if !argExpr.Type().IsCastableTo(formalParam.Type()) && argExpr.Type().Name() != formalParam.Type().Name() {
			return arg.Args{}, pmlexception.NewPMLExecutionException(e, fmt.Errorf("expected type %s, got type %s", formalParam.Type().Name(), argExpr.Type().Name()))
		}
		values[formalParam] = argValue
	}
	return arg.NewArgsFromMap(values), nil
}

func (e OperationInvokeExpression) ToFormattedString(indentLevel int) string {
	_ = indentLevel
	s := ""
	first := true
	for name, argValue := range e.actualArgsMap {
		if !first {
			s += ", "
		}
		first = false
		s += fmt.Sprintf("%s=%s", name, argValue.String())
	}
	return fmt.Sprintf("%s(%s)", e.name, s)
}

func (e OperationInvokeExpression) String() string { return e.ToFormattedString(0) }

func (e OperationInvokeExpression) AsType(targetType typepkg.Type) (Expression, error) {
	return AsType(e, targetType)
}

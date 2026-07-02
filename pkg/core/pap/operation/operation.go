package operation

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

type Op interface {
	GetName() string
	GetReturnType() typepkg.Type
	GetFormalParameters() []param.FormalParameter
	GetRequiredFormalParameters() []param.FormalParameter
	GetRequiredCapabilities() []reqcap.RequiredCapability
	GetEventParameters() []param.FormalParameter
	ValidateArgs(rawArgs map[string]any) (arg.Args, error)
	ValidateEventContextArgs(rawArgs map[string]any) (arg.Args, error)
	CanExecute(p modification.PAP, userCtx policyctx.UserContext, args arg.Args) error
	Execute(p modification.PAP, userCtx policyctx.UserContext, args arg.Args) (any, error)
}

type Operation struct {
	name                 string
	returnType           typepkg.Type
	parameters           []param.FormalParameter
	eventParameters      []param.FormalParameter
	requiredCapabilities []reqcap.RequiredCapability
	executeFunc          func(modification.PAP, policyctx.UserContext, arg.Args) (any, error)
}

var (
	NameParam       = param.NewFormalParameter("name", typepkg.STRING_TYPE)
	ARSetParam      = param.NewFormalParameter("arset", typepkg.ListOf(typepkg.STRING_TYPE))
	TypeParam       = param.NewFormalParameter("type", typepkg.STRING_TYPE)
	PropertiesParam = param.NewFormalParameter("properties", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE))
)

func NewOperation(name string, returnType typepkg.Type, parameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) Operation {
	eventParameters := append([]param.FormalParameter{}, parameters...)
	return Operation{name: name, returnType: returnType, parameters: parameters, eventParameters: eventParameters, requiredCapabilities: requiredCapabilities}
}

func NewOperationWithEvents(name string, returnType typepkg.Type, parameters, eventParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) Operation {
	return Operation{name: name, returnType: returnType, parameters: parameters, eventParameters: eventParameters, requiredCapabilities: requiredCapabilities}
}

func (o *Operation) WithExecutor(fn func(modification.PAP, policyctx.UserContext, arg.Args) (any, error)) *Operation {
	o.executeFunc = fn
	return o
}

func (o *Operation) WithVoidExecutor(fn func(modification.PAP, policyctx.UserContext, arg.Args) error) *Operation {
	o.executeFunc = func(p modification.PAP, userCtx policyctx.UserContext, args arg.Args) (any, error) {
		if err := fn(p, userCtx, args); err != nil {
			return nil, err
		}
		return nil, nil
	}
	return o
}

func (o Operation) Execute(p modification.PAP, userCtx policyctx.UserContext, args arg.Args) (any, error) {
	if o.executeFunc == nil {
		return nil, fmt.Errorf("operation %s has no executor", o.name)
	}
	return o.executeFunc(p, userCtx, args)
}

func (o Operation) GetName() string             { return o.name }
func (o Operation) GetReturnType() typepkg.Type { return o.returnType }
func (o Operation) GetFormalParameters() []param.FormalParameter {
	return append([]param.FormalParameter{}, o.parameters...)
}
func (o Operation) GetEventParameters() []param.FormalParameter {
	return append([]param.FormalParameter{}, o.eventParameters...)
}
func (o Operation) GetRequiredCapabilities() []reqcap.RequiredCapability {
	return append([]reqcap.RequiredCapability{}, o.requiredCapabilities...)
}

func (o Operation) GetRequiredFormalParameters() []param.FormalParameter {
	out := make([]param.FormalParameter, 0)
	for _, p := range o.parameters {
		if p.Required() {
			out = append(out, p)
		}
	}
	return out
}

func (o Operation) ValidateArgs(rawArgs map[string]any) (arg.Args, error) {
	return validateAgainstParameters(rawArgs, o.parameters, true)
}

func (o Operation) ValidateEventContextArgs(rawArgs map[string]any) (arg.Args, error) {
	return validateAgainstParameters(rawArgs, o.eventParameters, false)
}

func (o Operation) CanExecute(p modification.PAP, userCtx policyctx.UserContext, args arg.Args) error {
	if len(o.requiredCapabilities) == 0 {
		return nil
	}
	for _, req := range o.requiredCapabilities {
		ok, err := req.IsSatisfied(p, userCtx, args)
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
	}
	if p == nil || p.Query() == nil {
		return pdpunauth.WithMessage(fmt.Sprintf("%v cannot perform operation %s", userCtx, o.GetName()))
	}
	return pdpunauth.ForOperation(p.Query().Graph(), userCtx, o.GetName())
}

func validateAgainstParameters(rawArgs map[string]any, params []param.FormalParameter, requireAllRequired bool) (arg.Args, error) {
	rawArgNames := make(map[string]struct{}, len(rawArgs))
	for k := range rawArgs {
		rawArgNames[k] = struct{}{}
	}
	allParamNames := make(map[string]param.FormalParameter, len(params))
	requiredParamNames := make(map[string]struct{})
	for _, p := range params {
		allParamNames[p.Name()] = p
		if p.Required() {
			requiredParamNames[p.Name()] = struct{}{}
		}
	}
	for raw := range rawArgNames {
		if _, ok := allParamNames[raw]; !ok {
			return arg.Args{}, fmt.Errorf("unexpected args %v, expected %v", keys(rawArgNames), keysParam(allParamNames))
		}
	}
	if requireAllRequired {
		for required := range requiredParamNames {
			if _, ok := rawArgNames[required]; !ok {
				return arg.Args{}, fmt.Errorf("required args %v, received %v", keys(requiredParamNames), keys(rawArgNames))
			}
		}
	}
	built := make(map[param.FormalParameter]any)
	for name, value := range rawArgs {
		p := allParamNames[name]
		cast, err := p.ToExpectedType(value)
		if err != nil {
			return arg.Args{}, fmt.Errorf("invalid type for argument '%s': %w", name, err)
		}
		built[p] = cast
	}
	return arg.NewArgsFromMap(built), nil
}

func keys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func keysParam(m map[string]param.FormalParameter) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

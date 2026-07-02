package param

import typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"

type FormalParameter struct {
	name     string
	typ      typepkg.Type
	required bool
	isNode   bool
}

func NewFormalParameter(name string, typ typepkg.Type) FormalParameter {
	return FormalParameter{name: name, typ: typ, required: true}
}

func NewOptionalFormalParameter(name string, typ typepkg.Type, required bool) FormalParameter {
	return FormalParameter{name: name, typ: typ, required: required}
}

func (p FormalParameter) Name() string                        { return p.name }
func (p FormalParameter) Type() typepkg.Type                  { return p.typ }
func (p FormalParameter) Required() bool                      { return p.required }
func (p FormalParameter) IsNode() bool                        { return p.isNode }
func (p FormalParameter) ToExpectedType(obj any) (any, error) { return p.typ.Cast(obj) }

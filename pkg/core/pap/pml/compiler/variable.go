package compiler

import typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"

type Variable struct {
	name    string
	typ     typepkg.Type
	isConst bool
}

func NewVariable(name string, typ typepkg.Type, isConst bool) Variable {
	return Variable{name: name, typ: typ, isConst: isConst}
}

func (v Variable) Name() string       { return v.name }
func (v Variable) Type() typepkg.Type { return v.typ }
func (v Variable) IsConst() bool      { return v.isConst }

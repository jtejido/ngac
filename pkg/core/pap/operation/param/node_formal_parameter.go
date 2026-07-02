package param

import typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"

type NodeFormalParameter struct {
	FormalParameter
}

func newNodeFormalParameter(name string, typ typepkg.Type) NodeFormalParameter {
	return newNodeFormalParameterWithRequired(name, typ, true)
}

func newNodeFormalParameterWithRequired(name string, typ typepkg.Type, required bool) NodeFormalParameter {
	base := FormalParameter{name: name, typ: typ, required: required, isNode: true}
	return NodeFormalParameter{FormalParameter: base}
}

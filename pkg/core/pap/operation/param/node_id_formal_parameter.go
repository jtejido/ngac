package param

import typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"

type NodeIDFormalParameter struct{ NodeFormalParameter }

func NewNodeIDFormalParameter(name string) NodeIDFormalParameter {
	return NodeIDFormalParameter{NodeFormalParameter: newNodeFormalParameter(name, typepkg.LONG_TYPE)}
}

func NewOptionalNodeIDFormalParameter(name string, required bool) NodeIDFormalParameter {
	return NodeIDFormalParameter{NodeFormalParameter: newNodeFormalParameterWithRequired(name, typepkg.LONG_TYPE, required)}
}

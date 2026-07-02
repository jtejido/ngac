package param

import typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"

type NodeNameFormalParameter struct{ NodeFormalParameter }

func NewNodeNameFormalParameter(name string) NodeNameFormalParameter {
	return NodeNameFormalParameter{NodeFormalParameter: newNodeFormalParameter(name, typepkg.STRING_TYPE)}
}

func NewOptionalNodeNameFormalParameter(name string, required bool) NodeNameFormalParameter {
	return NodeNameFormalParameter{NodeFormalParameter: newNodeFormalParameterWithRequired(name, typepkg.STRING_TYPE, required)}
}

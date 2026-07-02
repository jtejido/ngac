package param

import typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"

type NodeIDListFormalParameter struct{ NodeFormalParameter }

func NewNodeIDListFormalParameter(name string) NodeIDListFormalParameter {
	return NodeIDListFormalParameter{NodeFormalParameter: newNodeFormalParameter(name, typepkg.ListOf(typepkg.LONG_TYPE))}
}

func NewOptionalNodeIDListFormalParameter(name string, required bool) NodeIDListFormalParameter {
	return NodeIDListFormalParameter{NodeFormalParameter: newNodeFormalParameterWithRequired(name, typepkg.ListOf(typepkg.LONG_TYPE), required)}
}

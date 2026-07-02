package param

import typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"

type NodeNameListFormalParameter struct{ NodeFormalParameter }

func NewNodeNameListFormalParameter(name string) NodeNameListFormalParameter {
	return NodeNameListFormalParameter{NodeFormalParameter: newNodeFormalParameter(name, typepkg.ListOf(typepkg.STRING_TYPE))}
}

func NewOptionalNodeNameListFormalParameter(name string, required bool) NodeNameListFormalParameter {
	return NodeNameListFormalParameter{NodeFormalParameter: newNodeFormalParameterWithRequired(name, typepkg.ListOf(typepkg.STRING_TYPE), required)}
}

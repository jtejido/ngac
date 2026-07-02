package id

import "github.com/jtejido/ngac/pkg/core/common/graph/node"

type IDGenerator interface {
	GenerateID(name string, typ node.NodeType) int64
}

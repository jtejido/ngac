package store

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type Vertex interface {
	ID() int64
	Name() string
	Type() node.NodeType
	Properties() map[string]string

	AdjacentDescendants() []int64
	AdjacentAscendants() []int64
	OutgoingAssociations() []papgraph.Association
	IncomingAssociations() []papgraph.Association

	AddAssignment(ascendant, descendant int64)
	DeleteAssignment(ascendant, descendant int64)
	AddAssociation(ua, target int64, arset accessright.AccessRightSet)
	DeleteAssociation(ua, target int64)
}

type BaseVertex struct {
	id   int64
	name string
	typ  node.NodeType
}

func NewBaseVertex(id int64, name string, typ node.NodeType) BaseVertex {
	return BaseVertex{id: id, name: name, typ: typ}
}

func (v BaseVertex) ID() int64           { return v.id }
func (v BaseVertex) Name() string        { return v.name }
func (v BaseVertex) Type() node.NodeType { return v.typ }

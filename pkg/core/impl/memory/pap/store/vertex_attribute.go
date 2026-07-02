package store

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type VertexAttribute struct {
	base                 BaseVertex
	descendants          []int64
	ascendants           []int64
	outgoingAssociations []papgraph.Association
	incomingAssociations []papgraph.Association
}

func NewVertexAttribute(id int64, name string, typ node.NodeType) *VertexAttribute {
	return &VertexAttribute{
		base:                 NewBaseVertex(id, name, typ),
		descendants:          []int64{},
		ascendants:           []int64{},
		outgoingAssociations: []papgraph.Association{},
		incomingAssociations: []papgraph.Association{},
	}
}

func (v VertexAttribute) ID() int64                     { return v.base.ID() }
func (v VertexAttribute) Name() string                  { return v.base.Name() }
func (v VertexAttribute) Type() node.NodeType           { return v.base.Type() }
func (v VertexAttribute) Properties() map[string]string { return map[string]string{} }
func (v VertexAttribute) AdjacentDescendants() []int64  { return append([]int64{}, v.descendants...) }
func (v VertexAttribute) AdjacentAscendants() []int64   { return append([]int64{}, v.ascendants...) }
func (v VertexAttribute) OutgoingAssociations() []papgraph.Association {
	return append([]papgraph.Association{}, v.outgoingAssociations...)
}
func (v VertexAttribute) IncomingAssociations() []papgraph.Association {
	return append([]papgraph.Association{}, v.incomingAssociations...)
}

func (v *VertexAttribute) AddAssignment(ascendant, descendant int64) {
	if ascendant == v.ID() {
		v.descendants = append(v.descendants, descendant)
		return
	}
	v.ascendants = append(v.ascendants, ascendant)
}

func (v *VertexAttribute) DeleteAssignment(ascendant, descendant int64) {
	if ascendant == v.ID() {
		v.descendants = deleteID(v.descendants, descendant)
		return
	}
	v.ascendants = deleteID(v.ascendants, ascendant)
}

func (v *VertexAttribute) AddAssociation(ua, target int64, arset accessright.AccessRightSet) {
	assoc := papgraph.NewAssociation(ua, target, arset)
	if ua == v.ID() {
		v.outgoingAssociations = append(v.outgoingAssociations, assoc)
		return
	}
	v.incomingAssociations = append(v.incomingAssociations, assoc)
}

func (v *VertexAttribute) DeleteAssociation(ua, target int64) {
	if ua == v.ID() {
		v.outgoingAssociations = deleteAssociation(v.outgoingAssociations, ua, target)
		return
	}
	v.incomingAssociations = deleteAssociation(v.incomingAssociations, ua, target)
}

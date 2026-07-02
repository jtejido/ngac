package store

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type VertexWithProps struct {
	base       BaseVertex
	vertex     Vertex
	properties map[string]string
}

func NewVertexWithProps(id int64, vertex Vertex, properties map[string]string) VertexWithProps {
	if properties == nil {
		properties = map[string]string{}
	}
	return VertexWithProps{
		base:       NewBaseVertex(id, vertex.Name(), vertex.Type()),
		vertex:     vertex,
		properties: properties,
	}
}

func (v VertexWithProps) ID() int64                     { return v.base.ID() }
func (v VertexWithProps) Name() string                  { return v.base.Name() }
func (v VertexWithProps) Type() node.NodeType           { return v.base.Type() }
func (v VertexWithProps) Properties() map[string]string { return copyStringMap(v.properties) }
func (v VertexWithProps) AdjacentDescendants() []int64 {
	return append([]int64{}, v.vertex.AdjacentDescendants()...)
}
func (v VertexWithProps) AdjacentAscendants() []int64 {
	return append([]int64{}, v.vertex.AdjacentAscendants()...)
}
func (v VertexWithProps) OutgoingAssociations() []papgraph.Association {
	return append([]papgraph.Association{}, v.vertex.OutgoingAssociations()...)
}
func (v VertexWithProps) IncomingAssociations() []papgraph.Association {
	return append([]papgraph.Association{}, v.vertex.IncomingAssociations()...)
}
func (v VertexWithProps) AddAssignment(ascendant, descendant int64) {
	v.vertex.AddAssignment(ascendant, descendant)
}
func (v VertexWithProps) DeleteAssignment(ascendant, descendant int64) {
	v.vertex.DeleteAssignment(ascendant, descendant)
}
func (v VertexWithProps) AddAssociation(ua, target int64, arset accessright.AccessRightSet) {
	v.vertex.AddAssociation(ua, target, arset)
}
func (v VertexWithProps) DeleteAssociation(ua, target int64) { v.vertex.DeleteAssociation(ua, target) }

package store

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type VertexLeaf struct {
	base        BaseVertex
	descendants []int64
}

func NewVertexLeaf(id int64, name string, typ node.NodeType) *VertexLeaf {
	return &VertexLeaf{
		base:        NewBaseVertex(id, name, typ),
		descendants: []int64{},
	}
}

func (v VertexLeaf) ID() int64                                    { return v.base.ID() }
func (v VertexLeaf) Name() string                                 { return v.base.Name() }
func (v VertexLeaf) Type() node.NodeType                          { return v.base.Type() }
func (v VertexLeaf) Properties() map[string]string                { return map[string]string{} }
func (v VertexLeaf) AdjacentDescendants() []int64                 { return append([]int64{}, v.descendants...) }
func (v VertexLeaf) AdjacentAscendants() []int64                  { return []int64{} }
func (v VertexLeaf) OutgoingAssociations() []papgraph.Association { return []papgraph.Association{} }
func (v VertexLeaf) IncomingAssociations() []papgraph.Association { return []papgraph.Association{} }
func (v *VertexLeaf) AddAssignment(_ int64, descendant int64) {
	v.descendants = append(v.descendants, descendant)
}
func (v *VertexLeaf) DeleteAssignment(_ int64, descendant int64) {
	v.descendants = deleteID(v.descendants, descendant)
}
func (v *VertexLeaf) AddAssociation(_ int64, _ int64, _ accessright.AccessRightSet) {
}
func (v *VertexLeaf) DeleteAssociation(_ int64, _ int64) {
}

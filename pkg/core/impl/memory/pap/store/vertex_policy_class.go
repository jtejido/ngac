package store

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type VertexPolicyClass struct {
	base       BaseVertex
	ascendants []int64
}

func NewVertexPolicyClass(id int64, name string) *VertexPolicyClass {
	return &VertexPolicyClass{
		base:       NewBaseVertex(id, name, node.PC),
		ascendants: []int64{},
	}
}

func (v VertexPolicyClass) ID() int64                     { return v.base.ID() }
func (v VertexPolicyClass) Name() string                  { return v.base.Name() }
func (v VertexPolicyClass) Type() node.NodeType           { return v.base.Type() }
func (v VertexPolicyClass) Properties() map[string]string { return map[string]string{} }
func (v VertexPolicyClass) AdjacentDescendants() []int64  { return []int64{} }
func (v VertexPolicyClass) AdjacentAscendants() []int64   { return append([]int64{}, v.ascendants...) }
func (v VertexPolicyClass) OutgoingAssociations() []papgraph.Association {
	return []papgraph.Association{}
}
func (v VertexPolicyClass) IncomingAssociations() []papgraph.Association {
	return []papgraph.Association{}
}
func (v *VertexPolicyClass) AddAssignment(ascendant, _ int64) {
	v.ascendants = append(v.ascendants, ascendant)
}
func (v *VertexPolicyClass) DeleteAssignment(ascendant, _ int64) {
	v.ascendants = deleteID(v.ascendants, ascendant)
}
func (v *VertexPolicyClass) AddAssociation(_ int64, _ int64, _ accessright.AccessRightSet) {
}
func (v *VertexPolicyClass) DeleteAssociation(_ int64, _ int64) {
}

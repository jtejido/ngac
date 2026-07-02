package prohibition

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type NodeProhibition struct {
	*Prohibition
	NodeID int64
}

func NewNodeProhibition(name string, nodeID int64, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) *NodeProhibition {
	base := NewProhibition(name, accessRightSet, inclusionSet, exclusionSet, isConjunctive)
	base.NodeID = &nodeID
	return &NodeProhibition{
		Prohibition: base,
		NodeID:      nodeID,
	}
}

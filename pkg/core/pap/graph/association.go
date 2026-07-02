package graph

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type Association struct {
	source int64
	target int64
	arset  accessright.AccessRightSet
}

func NewAssociation(source, target int64, arset accessright.AccessRightSet) Association {
	return Association{source: source, target: target, arset: arset}
}

func (a Association) Source() int64                              { return a.source }
func (a Association) Target() int64                              { return a.target }
func (a Association) AccessRightSet() accessright.AccessRightSet { return a.arset }

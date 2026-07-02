package prohibition

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type Prohibition struct {
	Name           string
	AccessRightSet accessright.AccessRightSet
	InclusionSet   map[int64]struct{}
	ExclusionSet   map[int64]struct{}
	IsConjunctive  bool
	NodeID         *int64
	UserID         *int64
	Process        string
}

func NewProhibition(name string, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) *Prohibition {
	return &Prohibition{
		Name:           name,
		AccessRightSet: accessRightSet,
		InclusionSet:   cloneIDs(inclusionSet),
		ExclusionSet:   cloneIDs(exclusionSet),
		IsConjunctive:  isConjunctive,
	}
}

func (p *Prohibition) AccessRights() accessright.AccessRightSet {
	return p.AccessRightSet
}

func (p *Prohibition) Inclusions() map[int64]struct{} {
	return p.InclusionSet
}

func (p *Prohibition) Exclusions() map[int64]struct{} {
	return p.ExclusionSet
}

func (p *Prohibition) Conjunctive() bool {
	return p.IsConjunctive
}

func (p *Prohibition) SubjectNodeID() (int64, bool) {
	if p == nil || p.NodeID == nil {
		return 0, false
	}
	return *p.NodeID, true
}

func (p *Prohibition) SubjectUserID() (int64, bool) {
	if p == nil || p.UserID == nil {
		return 0, false
	}
	return *p.UserID, true
}

func cloneIDs(in map[int64]struct{}) map[int64]struct{} {
	if in == nil {
		return map[int64]struct{}{}
	}
	out := make(map[int64]struct{}, len(in))
	for k := range in {
		out[k] = struct{}{}
	}
	return out
}

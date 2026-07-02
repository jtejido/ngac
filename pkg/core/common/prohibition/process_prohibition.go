package prohibition

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type ProcessProhibition struct {
	*Prohibition
	UserID  int64
	Process string
}

func NewProcessProhibition(name string, userID int64, process string, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) *ProcessProhibition {
	base := NewProhibition(name, accessRightSet, inclusionSet, exclusionSet, isConjunctive)
	base.UserID = &userID
	base.Process = process
	return &ProcessProhibition{
		Prohibition: base,
		UserID:      userID,
		Process:     process,
	}
}

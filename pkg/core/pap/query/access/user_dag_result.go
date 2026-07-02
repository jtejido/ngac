package access

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type UserDagResult struct {
	borderTargets map[int64]accessright.AccessRightSet
	prohibitions  []accessright.ProhibitionLike
}

func NewUserDagResult(borderTargets map[int64]accessright.AccessRightSet, prohibitions []accessright.ProhibitionLike) UserDagResult {
	return UserDagResult{
		borderTargets: borderTargets,
		prohibitions:  prohibitions,
	}
}

func (u UserDagResult) Prohibitions() []accessright.ProhibitionLike {
	return u.prohibitions
}

func (u UserDagResult) BorderTargets() map[int64]accessright.AccessRightSet {
	return u.borderTargets
}

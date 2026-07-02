package modification

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type ProhibitionsModification interface {
	CreateNodeProhibition(name string, nodeID int64, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error
	CreateProcessProhibition(name string, userID int64, process string, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error
	DeleteProhibition(name string) error
}

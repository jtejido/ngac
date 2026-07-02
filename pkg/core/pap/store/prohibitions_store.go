package store

import (
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/common/tx"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type ProhibitionsStore interface {
	tx.Transactional

	CreateNodeProhibition(name string, nodeID int64, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error
	CreateProcessProhibition(name string, userID int64, process string, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error
	DeleteProhibition(name string) error

	GetAllProhibitions() ([]prohibition.Prohibition, error)
	GetNodeProhibitions(nodeID int64) ([]prohibition.Prohibition, error)
	GetProcessProhibitions(process string) ([]prohibition.Prohibition, error)
	GetProhibition(name string) (*prohibition.Prohibition, error)
	ProhibitionExists(name string) (bool, error)
}

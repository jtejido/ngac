package store

import (
	"github.com/jtejido/ngac/pkg/core/common/tx"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type OperationsStore interface {
	tx.Transactional

	SetResourceAccessRights(resourceAccessRights accessright.AccessRightSet) error
	CreateOperation(op any) error
	DeleteOperation(name string) error

	GetResourceAccessRights() (accessright.AccessRightSet, error)
	GetOperations() ([]any, error)
	GetOperationNames() ([]string, error)
	GetOperation(name string) (any, error)
	OperationExists(name string) (bool, error)
}

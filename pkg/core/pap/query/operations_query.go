package query

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type OperationsQuery interface {
	GetResourceAccessRights() (accessright.AccessRightSet, error)
	GetOperations() ([]any, error)
	GetOperationNames() ([]string, error)
	GetOperation(name string) (any, error)
	OperationExists(name string) (bool, error)
}

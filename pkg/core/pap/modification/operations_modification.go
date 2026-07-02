package modification

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type OperationsModification interface {
	SetResourceAccessRights(resourceAccessRights accessright.AccessRightSet) error
	CreateOperation(op any) error
	DeleteOperation(name string) error
}

package modification

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type GraphModification interface {
	CreatePolicyClass(name string) (int64, error)
	CreateUserAttribute(name string, assignments []int64) (int64, error)
	CreateObjectAttribute(name string, assignments []int64) (int64, error)
	CreateObject(name string, assignments []int64) (int64, error)
	CreateUser(name string, assignments []int64) (int64, error)
	SetNodeProperties(id int64, properties map[string]string) error
	DeleteNode(id int64) error
	Assign(ascID int64, descendants []int64) error
	Deassign(ascendant int64, descendants []int64) error
	Associate(ua int64, target int64, accessRights accessright.AccessRightSet) error
	Dissociate(ua int64, target int64) error
}

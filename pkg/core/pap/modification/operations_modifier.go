package modification

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/opreg"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type operationRegistry interface {
	PluginExists(name string) bool
}

type OperationsModifier struct {
	Modifier
	pluginRegistry operationRegistry
}

func NewOperationsModifier(policyStore store.PolicyStore, pluginRegistry operationRegistry) *OperationsModifier {
	return &OperationsModifier{
		Modifier:       NewModifier(policyStore),
		pluginRegistry: pluginRegistry,
	}
}

func (m *OperationsModifier) SetResourceAccessRights(resourceAccessRights accessright.AccessRightSet) error {
	if err := m.checkSetResourceAccessRightsInput(resourceAccessRights); err != nil {
		return err
	}
	return m.policyStore.Operations().SetResourceAccessRights(resourceAccessRights)
}

func (m *OperationsModifier) CreateOperation(op any) error {
	name, err := modifierOperationName(op)
	if err != nil {
		return err
	}
	exists, err := m.operationExists(name)
	if err != nil {
		return err
	}
	if exists {
		return exception.NewOperationExistsException(name)
	}
	return m.policyStore.Operations().CreateOperation(op)
}

func (m *OperationsModifier) DeleteOperation(name string) error {
	if m.pluginRegistry != nil && m.pluginRegistry.PluginExists(name) {
		return &CannotDeletePluginOperationException{name: name}
	}

	exists, err := m.policyStore.Operations().OperationExists(name)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}
	return m.policyStore.Operations().DeleteOperation(name)
}

func (m *OperationsModifier) checkSetResourceAccessRightsInput(accessRightSet accessright.AccessRightSet) error {
	for accessRight := range accessRightSet {
		if accessright.IsAdminAccessRight(accessRight) || accessright.IsWildcardAccessRight(accessRight) {
			return exception.NewAdminAccessRightExistsException(accessRight)
		}
	}
	return nil
}

func (m *OperationsModifier) operationExists(name string) (bool, error) {
	exists, err := m.policyStore.Operations().OperationExists(name)
	if err != nil {
		return false, err
	}
	if exists {
		return true, nil
	}
	if opreg.IsAdminOperation(name) {
		return true, nil
	}
	return m.pluginRegistry != nil && m.pluginRegistry.PluginExists(name), nil
}

type CannotDeletePluginOperationException struct {
	name string
}

func (e CannotDeletePluginOperationException) Error() string {
	return fmt.Sprintf("cannot delete plugin operation %s", e.name)
}

func modifierOperationName(op any) (string, error) {
	if named, ok := op.(interface{ GetName() string }); ok {
		return named.GetName(), nil
	}
	return "", exception.NewPMException("operation has no name")
}

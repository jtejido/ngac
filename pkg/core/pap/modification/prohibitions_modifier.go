package modification

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type ProhibitionsModifier struct {
	Modifier
}

func NewProhibitionsModifier(policyStore store.PolicyStore) *ProhibitionsModifier {
	return &ProhibitionsModifier{Modifier: NewModifier(policyStore)}
}

func (m *ProhibitionsModifier) CreateNodeProhibition(name string, nodeID int64, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	if err := m.checkCreateInput(name, nodeID, accessRightSet, inclusionSet, exclusionSet); err != nil {
		return err
	}
	return m.policyStore.Prohibitions().CreateNodeProhibition(name, nodeID, accessRightSet, inclusionSet, exclusionSet, isConjunctive)
}

func (m *ProhibitionsModifier) CreateProcessProhibition(name string, userID int64, process string, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	if err := m.checkCreateInput(name, userID, accessRightSet, inclusionSet, exclusionSet); err != nil {
		return err
	}
	return m.policyStore.Prohibitions().CreateProcessProhibition(name, userID, process, accessRightSet, inclusionSet, exclusionSet, isConjunctive)
}

func (m *ProhibitionsModifier) DeleteProhibition(name string) error {
	proceed, err := m.checkDeleteInput(name)
	if err != nil || !proceed {
		return err
	}
	return m.policyStore.Prohibitions().DeleteProhibition(name)
}

func (m *ProhibitionsModifier) checkCreateInput(name string, nodeID int64, accessRightSet accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}) error {
	exists, err := m.policyStore.Prohibitions().ProhibitionExists(name)
	if err != nil {
		return err
	}
	if exists {
		return exception.NewProhibitionExistsException(name)
	}

	resourceAccessRights, err := m.policyStore.Operations().GetResourceAccessRights()
	if err != nil {
		return err
	}
	if err := accessright.ValidateAccessRights(resourceAccessRights, accessRightSetToSlice(accessRightSet)); err != nil {
		return err
	}
	if err := m.checkProhibitionSubjectExists(nodeID); err != nil {
		return err
	}
	return m.checkProhibitionContainersExist(inclusionSet, exclusionSet)
}

func (m *ProhibitionsModifier) checkDeleteInput(name string) (bool, error) {
	return m.policyStore.Prohibitions().ProhibitionExists(name)
}

func (m *ProhibitionsModifier) checkProhibitionSubjectExists(nodeID int64) error {
	exists, err := m.policyStore.Graph().NodeExistsByID(nodeID)
	if err != nil {
		return err
	}
	if !exists {
		return exception.NewNodeDoesNotExistExceptionByID(nodeID)
	}
	return nil
}

func (m *ProhibitionsModifier) checkProhibitionContainersExist(inclusionSet, exclusionSet map[int64]struct{}) error {
	for inclusion := range inclusionSet {
		exists, err := m.policyStore.Graph().NodeExistsByID(inclusion)
		if err != nil {
			return err
		}
		if !exists {
			return exception.NewNodeDoesNotExistExceptionByID(inclusion)
		}
	}
	for exclusion := range exclusionSet {
		exists, err := m.policyStore.Graph().NodeExistsByID(exclusion)
		if err != nil {
			return err
		}
		if !exists {
			return exception.NewNodeDoesNotExistExceptionByID(exclusion)
		}
	}
	return nil
}

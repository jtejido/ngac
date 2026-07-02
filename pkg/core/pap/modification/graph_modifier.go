package modification

import (
	"fmt"
	"slices"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	commonprohibition "github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/id"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type GraphModifier struct {
	Modifier
	idGenerator id.IDGenerator
}

func NewGraphModifier(policyStore store.PolicyStore, idGenerator id.IDGenerator) *GraphModifier {
	return &GraphModifier{
		Modifier:    NewModifier(policyStore),
		idGenerator: idGenerator,
	}
}

func (m *GraphModifier) GetIDGenerator() id.IDGenerator {
	return m.idGenerator
}

func (m *GraphModifier) SetIDGenerator(idGenerator id.IDGenerator) {
	m.idGenerator = idGenerator
}

func (m *GraphModifier) CreatePolicyClass(name string) (int64, error) {
	idValue := m.idGenerator.GenerateID(name, node.PC)

	if name == admin.PMAdminPC.NodeName() {
		return admin.PMAdminPC.NodeID(), nil
	}
	exists, err := m.policyStore.Graph().NodeExistsByName(name)
	if err != nil {
		return 0, err
	}
	if exists {
		return 0, exception.NewNodeNameExistsException(name)
	}

	if err := m.policyStore.Graph().CreateNode(idValue, name, node.PC); err != nil {
		return 0, err
	}
	return idValue, nil
}

func (m *GraphModifier) CreateUserAttribute(name string, assignments []int64) (int64, error) {
	return m.createNonPolicyClassNode(name, node.UA, assignments)
}

func (m *GraphModifier) CreateObjectAttribute(name string, assignments []int64) (int64, error) {
	return m.createNonPolicyClassNode(name, node.OA, assignments)
}

func (m *GraphModifier) CreateObject(name string, assignments []int64) (int64, error) {
	return m.createNonPolicyClassNode(name, node.O, assignments)
}

func (m *GraphModifier) CreateUser(name string, assignments []int64) (int64, error) {
	return m.createNonPolicyClassNode(name, node.U, assignments)
}

func (m *GraphModifier) SetNodeProperties(idValue int64, properties map[string]string) error {
	if err := m.checkSetNodePropertiesInput(idValue); err != nil {
		return err
	}
	return m.policyStore.Graph().SetNodeProperties(idValue, properties)
}

func (m *GraphModifier) DeleteNode(idValue int64) error {
	proceed, err := m.checkDeleteNodeInput(idValue)
	if err != nil || !proceed {
		return err
	}
	return m.policyStore.Graph().DeleteNode(idValue)
}

func (m *GraphModifier) Assign(ascID int64, descendants []int64) error {
	for _, descendant := range descendants {
		proceed, err := m.checkAssignInput(ascID, descendant)
		if err != nil {
			return err
		}
		if !proceed {
			continue
		}
		if err := m.policyStore.Graph().CreateAssignment(ascID, descendant); err != nil {
			return err
		}
	}
	return nil
}

func (m *GraphModifier) Deassign(ascendant int64, descendants []int64) error {
	for _, descendant := range descendants {
		proceed, err := m.checkDeassignInput(ascendant, descendant)
		if err != nil {
			return err
		}
		if !proceed {
			continue
		}
		if err := m.policyStore.Graph().DeleteAssignment(ascendant, descendant); err != nil {
			return err
		}
	}
	return nil
}

func (m *GraphModifier) Associate(ua int64, target int64, accessRights accessright.AccessRightSet) error {
	if err := m.checkAssociateInput(ua, target, accessRights); err != nil {
		return err
	}
	return m.policyStore.Graph().CreateAssociation(ua, target, accessRights)
}

func (m *GraphModifier) Dissociate(ua int64, target int64) error {
	proceed, err := m.checkDissociateInput(ua, target)
	if err != nil || !proceed {
		return err
	}
	return m.policyStore.Graph().DeleteAssociation(ua, target)
}

func (m *GraphModifier) checkAssignmentDoesNotCreateLoop(ascendant, descendant int64) error {
	loop := false
	walker := papdag.NewDepthFirstGraphWalker(m.policyStore.Graph().GetAdjacentDescendants)
	walker.WithVisitor(func(visited int64) error {
		if visited == ascendant {
			loop = true
		}
		return nil
	})
	walker.WithAllPathShortCircuit(func(visited int64) (bool, error) { return visited == ascendant, nil })
	if err := walker.Walk(descendant); err != nil {
		return err
	}
	if loop {
		ascNode, err := m.policyStore.Graph().GetNodeByID(ascendant)
		if err != nil {
			return err
		}
		descNode, err := m.policyStore.Graph().GetNodeByID(descendant)
		if err != nil {
			return err
		}
		return exception.NewAssignmentCausesLoopException(ascNode.GetName(), descNode.GetName())
	}
	return nil
}

func (m *GraphModifier) checkSetNodePropertiesInput(idValue int64) error {
	exists, err := m.policyStore.Graph().NodeExistsByID(idValue)
	if err != nil {
		return err
	}
	if !exists {
		return exception.NewNodeDoesNotExistExceptionByID(idValue)
	}
	return nil
}

func (m *GraphModifier) checkDeleteNodeInput(idValue int64) (bool, error) {
	if admin.IsAdminPolicyNode(idValue) {
		return false, exception.NewCannotDeleteAdminPolicyConfigException()
	}
	exists, err := m.policyStore.Graph().NodeExistsByID(idValue)
	if err != nil {
		return false, err
	}
	if !exists {
		return false, nil
	}

	ascendants, err := m.policyStore.Graph().GetAdjacentAscendants(idValue)
	if err != nil {
		if _, ok := err.(*exception.NodeDoesNotExistException); ok {
			return false, nil
		}
		return false, err
	}
	if len(ascendants) != 0 {
		existingNode, err := m.policyStore.Graph().GetNodeByID(idValue)
		if err != nil {
			return false, err
		}
		return false, exception.NewNodeHasAscendantsException(existingNode.GetName())
	}

	if err := m.checkIfNodeInProhibition(idValue); err != nil {
		return false, err
	}
	if err := m.checkIfNodeIsObligationAuthor(idValue); err != nil {
		return false, err
	}
	return true, nil
}

func (m *GraphModifier) checkIfNodeInProhibition(idValue int64) error {
	prohibitions, err := m.policyStore.Prohibitions().GetAllProhibitions()
	if err != nil {
		return err
	}
	for _, p := range prohibitions {
		if nodeInProhibition(idValue, p) {
			n, err := m.policyStore.Graph().GetNodeByID(idValue)
			if err != nil {
				return err
			}
			return exception.NewNodeReferencedInProhibitionException(n.GetName(), p.Name)
		}
	}
	return nil
}

func (m *GraphModifier) checkIfNodeIsObligationAuthor(idValue int64) error {
	obligationsWithAuthor, err := m.policyStore.Obligations().GetObligationsWithAuthor(policyctx.UserNodeByID(idValue))
	if err != nil {
		return err
	}
	if len(obligationsWithAuthor) == 0 {
		return nil
	}

	obligationNames := make([]string, 0, len(obligationsWithAuthor))
	for _, item := range obligationsWithAuthor {
		obligationNames = append(obligationNames, item.Name())
	}

	n, err := m.policyStore.Graph().GetNodeByID(idValue)
	if err != nil {
		return err
	}
	return exception.NewNodeReferencedInObligationException(n.GetName(), obligationNames)
}

func (m *GraphModifier) checkAssignInput(ascendant, descendant int64) (bool, error) {
	ascExists, err := m.policyStore.Graph().NodeExistsByID(ascendant)
	if err != nil {
		return false, err
	}
	if !ascExists {
		return false, exception.NewNodeDoesNotExistExceptionByID(ascendant)
	}
	descExists, err := m.policyStore.Graph().NodeExistsByID(descendant)
	if err != nil {
		return false, err
	}
	if !descExists {
		return false, exception.NewNodeDoesNotExistExceptionByID(descendant)
	}

	descendants, err := m.policyStore.Graph().GetAdjacentDescendants(ascendant)
	if err != nil {
		return false, err
	}
	if slices.Contains(descendants, descendant) {
		return false, nil
	}

	ascNode, err := m.policyStore.Graph().GetNodeByID(ascendant)
	if err != nil {
		return false, err
	}
	descNode, err := m.policyStore.Graph().GetNodeByID(descendant)
	if err != nil {
		return false, err
	}

	if err := CheckAssignment(ascNode.GetType(), descNode.GetType()); err != nil {
		return false, err
	}
	if err := m.checkAssignmentDoesNotCreateLoop(ascendant, descendant); err != nil {
		return false, err
	}
	return true, nil
}

func (m *GraphModifier) checkDeassignInput(ascendant, descendant int64) (bool, error) {
	ascExists, err := m.policyStore.Graph().NodeExistsByID(ascendant)
	if err != nil {
		return false, err
	}
	if !ascExists {
		return false, exception.NewNodeDoesNotExistExceptionByID(ascendant)
	}
	descExists, err := m.policyStore.Graph().NodeExistsByID(descendant)
	if err != nil {
		return false, err
	}
	if !descExists {
		return false, exception.NewNodeDoesNotExistExceptionByID(descendant)
	}
	if admin.IsAdminPolicyAssignment(ascendant, descendant) {
		return false, exception.NewCannotDeleteAdminPolicyConfigException()
	}

	descs, err := m.policyStore.Graph().GetAdjacentDescendants(ascendant)
	if err != nil {
		return false, err
	}
	if !slices.Contains(descs, descendant) {
		return false, nil
	}
	if len(descs) == 1 {
		ascNode, err := m.policyStore.Graph().GetNodeByID(ascendant)
		if err != nil {
			return false, err
		}
		descNode, err := m.policyStore.Graph().GetNodeByID(descendant)
		if err != nil {
			return false, err
		}
		return false, exception.NewDisconnectedNodeException(ascNode.GetName(), descNode.GetName())
	}
	return true, nil
}

func (m *GraphModifier) checkAssociateInput(ua, target int64, accessRights accessright.AccessRightSet) error {
	uaExists, err := m.policyStore.Graph().NodeExistsByID(ua)
	if err != nil {
		return err
	}
	if !uaExists {
		return exception.NewNodeDoesNotExistExceptionByID(ua)
	}
	targetExists, err := m.policyStore.Graph().NodeExistsByID(target)
	if err != nil {
		return err
	}
	if !targetExists {
		return exception.NewNodeDoesNotExistExceptionByID(target)
	}

	uaNode, err := m.policyStore.Graph().GetNodeByID(ua)
	if err != nil {
		return err
	}
	targetNode, err := m.policyStore.Graph().GetNodeByID(target)
	if err != nil {
		return err
	}

	resourceAccessRights, err := m.policyStore.Operations().GetResourceAccessRights()
	if err != nil {
		return err
	}
	if err := accessright.ValidateAccessRights(resourceAccessRights, accessRightSetToSlice(accessRights)); err != nil {
		return err
	}

	return CheckAssociation(uaNode.GetType(), targetNode.GetType())
}

func (m *GraphModifier) checkDissociateInput(ua, target int64) (bool, error) {
	uaExists, err := m.policyStore.Graph().NodeExistsByID(ua)
	if err != nil {
		return false, err
	}
	if !uaExists {
		return false, exception.NewNodeDoesNotExistExceptionByID(ua)
	}
	targetExists, err := m.policyStore.Graph().NodeExistsByID(target)
	if err != nil {
		return false, err
	}
	if !targetExists {
		return false, exception.NewNodeDoesNotExistExceptionByID(target)
	}

	associations, err := m.policyStore.Graph().GetAssociationsWithSource(ua)
	if err != nil {
		return false, err
	}
	for _, association := range associations {
		if association.Source() == ua && association.Target() == target {
			return true, nil
		}
	}
	return false, nil
}

func nodeInProhibition(idValue int64, p commonprohibition.Prohibition) bool {
	if nodeID, ok := p.SubjectNodeID(); ok && nodeID == idValue {
		return true
	}
	if userID, ok := p.SubjectUserID(); ok && userID == idValue {
		return true
	}
	if _, ok := p.InclusionSet[idValue]; ok {
		return true
	}
	if _, ok := p.ExclusionSet[idValue]; ok {
		return true
	}
	return false
}

func (m *GraphModifier) createNonPolicyClassNode(name string, typ node.NodeType, descendants []int64) (int64, error) {
	idValue := m.idGenerator.GenerateID(name, typ)

	for _, adminNode := range []admin.AdminPolicyNode{
		admin.PMAdminBaseOA,
		admin.PMAdminPolicyClasses,
		admin.PMAdminObligations,
		admin.PMAdminProhibitions,
		admin.PMAdminOperations,
		admin.PMAdminRoutines,
	} {
		if name == adminNode.NodeName() {
			return adminNode.NodeID(), nil
		}
	}

	existsByName, err := m.policyStore.Graph().NodeExistsByName(name)
	if err != nil {
		return 0, err
	}
	if existsByName {
		return 0, exception.NewNodeNameExistsException(name)
	}
	existsByID, err := m.policyStore.Graph().NodeExistsByID(idValue)
	if err != nil {
		return 0, err
	}
	if existsByID {
		return 0, exception.NewNodeIDExistsException(idValue)
	}
	if len(descendants) == 0 {
		return 0, exception.NewDisconnectedNodeTypeException(name, typ)
	}

	for _, assignment := range descendants {
		assignNode, err := m.policyStore.Graph().GetNodeByID(assignment)
		if err != nil {
			return 0, err
		}
		if name == assignNode.GetName() {
			return 0, exception.NewAssignmentCausesLoopException(name, assignNode.GetName())
		}
		if err := CheckAssignment(typ, assignNode.GetType()); err != nil {
			return 0, err
		}
	}

	return RunTxWithResult(m.Modifier, func() (int64, error) {
		if err := m.policyStore.Graph().CreateNode(idValue, name, typ); err != nil {
			return 0, err
		}
		for _, desc := range descendants {
			if err := m.policyStore.Graph().CreateAssignment(idValue, desc); err != nil {
				return 0, err
			}
		}
		return idValue, nil
	})
}

var validAssociations = map[node.NodeType]map[node.NodeType]struct{}{
	node.PC: {},
	node.OA: {},
	node.O:  {},
	node.UA: {node.UA: {}, node.OA: {}, node.O: {}},
	node.U:  {},
}

func CheckAssociation(uaType, targetType node.NodeType) error {
	check := validAssociations[uaType]
	if _, ok := check[targetType]; !ok {
		return exception.NewInvalidAssociationException(fmt.Sprintf("cannot associate a node of type %s to a node of type %s", uaType, targetType))
	}
	return nil
}

var validAssignments = map[node.NodeType]map[node.NodeType]struct{}{
	node.PC: {},
	node.OA: {node.OA: {}, node.PC: {}},
	node.O:  {node.OA: {}, node.PC: {}},
	node.UA: {node.UA: {}, node.PC: {}},
	node.U:  {node.UA: {}},
}

func CheckAssignment(ascType, dscType node.NodeType) error {
	check := validAssignments[ascType]
	if _, ok := check[dscType]; !ok {
		return exception.NewInvalidAssignmentException(fmt.Sprintf("cannot assign a node of type %s to a node of type %s", ascType, dscType))
	}
	return nil
}

func accessRightSetToSlice(accessRights accessright.AccessRightSet) []string {
	out := make([]string, 0, len(accessRights))
	for accessRight := range accessRights {
		out = append(out, accessRight)
	}
	return out
}

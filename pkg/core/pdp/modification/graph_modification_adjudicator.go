package modification

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
)

type GraphModificationAdjudicator struct {
	exec OperationExecutor
}

func NewGraphModificationAdjudicator(executor OperationExecutor) GraphModificationAdjudicator {
	return GraphModificationAdjudicator{exec: executor}
}

func (m GraphModificationAdjudicator) CreatePolicyClass(name string) (int64, error) {
	result, err := m.exec(papgraph.NewCreatePolicyClassOp(), map[string]any{"name": name})
	if err != nil {
		return 0, err
	}
	return result.(int64), nil
}

func (m GraphModificationAdjudicator) CreateUserAttribute(name string, assignments []int64) (int64, error) {
	result, err := m.exec(papgraph.NewCreateUserAttributeOp(), map[string]any{"name": name, "descendants": assignments})
	if err != nil {
		return 0, err
	}
	return result.(int64), nil
}

func (m GraphModificationAdjudicator) CreateObjectAttribute(name string, assignments []int64) (int64, error) {
	result, err := m.exec(papgraph.NewCreateObjectAttributeOp(), map[string]any{"name": name, "descendants": assignments})
	if err != nil {
		return 0, err
	}
	return result.(int64), nil
}

func (m GraphModificationAdjudicator) CreateObject(name string, assignments []int64) (int64, error) {
	result, err := m.exec(papgraph.NewCreateObjectOp(), map[string]any{"name": name, "descendants": assignments})
	if err != nil {
		return 0, err
	}
	return result.(int64), nil
}

func (m GraphModificationAdjudicator) CreateUser(name string, assignments []int64) (int64, error) {
	result, err := m.exec(papgraph.NewCreateUserOp(), map[string]any{"name": name, "descendants": assignments})
	if err != nil {
		return 0, err
	}
	return result.(int64), nil
}

func (m GraphModificationAdjudicator) SetNodeProperties(id int64, properties map[string]string) error {
	_, err := m.exec(papgraph.NewSetNodePropertiesOp(), map[string]any{"id": id, "properties": properties})
	return err
}

func (m GraphModificationAdjudicator) DeleteNode(id int64) error {
	_, err := m.exec(papgraph.NewDeleteNodeOp(), map[string]any{"id": id})
	return err
}

func (m GraphModificationAdjudicator) Assign(ascID int64, descendants []int64) error {
	_, err := m.exec(papgraph.NewAssignOp(), map[string]any{"ascendant": ascID, "descendants": descendants})
	return err
}

func (m GraphModificationAdjudicator) Deassign(ascendant int64, descendants []int64) error {
	_, err := m.exec(papgraph.NewDeassignOp(), map[string]any{"ascendant": ascendant, "descendants": descendants})
	return err
}

func (m GraphModificationAdjudicator) Associate(ua int64, target int64, accessRights accessright.AccessRightSet) error {
	_, err := m.exec(papgraph.NewAssociateOp(), map[string]any{"ua": ua, "target": target, "arset": idsToStrings(accessRights)})
	return err
}

func (m GraphModificationAdjudicator) Dissociate(ua int64, target int64) error {
	_, err := m.exec(papgraph.NewDissociateOp(), map[string]any{"ua": ua, "target": target})
	return err
}

func idsToStrings(in accessright.AccessRightSet) []string {
	out := make([]string, 0, len(in))
	for value := range in {
		out = append(out, value)
	}
	return out
}

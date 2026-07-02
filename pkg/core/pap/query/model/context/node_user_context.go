package context

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
)

type NodeUserContext struct {
	ID      int64
	Name    string
	Process string
}

func UserNodeByID(id int64) NodeUserContext {
	return NodeUserContext{ID: id}
}

func UserNodeByName(name string) NodeUserContext {
	return NodeUserContext{ID: -1, Name: name}
}

func UserNodeByIDWithProcess(id int64, process string) NodeUserContext {
	return NodeUserContext{ID: id, Process: process}
}

func UserNodeByNameWithProcess(name, process string) NodeUserContext {
	return NodeUserContext{ID: -1, Name: name, Process: process}
}

func (c NodeUserContext) GetProcess() string {
	return c.Process
}

func (c NodeUserContext) ResolveNodeIDs(lookup NodeLookup) ([]int64, error) {
	if c.Name != "" {
		node, err := lookup.GetNodeByName(c.Name)
		if err != nil {
			return nil, err
		}
		return []int64{node.GetID()}, nil
	}
	return []int64{c.ID}, nil
}

func (c NodeUserContext) ToEventContextUser(lookup NodeLookup) (event.EventContextUser, error) {
	if c.Name != "" {
		return event.NewEventContextUserWithProcess(c.Name, c.Process), nil
	}
	node, err := lookup.GetNodeByID(c.ID)
	if err != nil {
		return event.EventContextUser{}, err
	}
	return event.NewEventContextUserWithProcess(node.GetName(), c.Process), nil
}

func (c NodeUserContext) String() string {
	if c.Name != "" {
		if c.Process == "" {
			return fmt.Sprintf("{user: %s}", c.Name)
		}
		return fmt.Sprintf("{user: %s, process: %s}", c.Name, c.Process)
	}
	if c.Process == "" {
		return fmt.Sprintf("{user: %d}", c.ID)
	}
	return fmt.Sprintf("{user: %d, process: %s}", c.ID, c.Process)
}

package context

import "github.com/jtejido/ngac/pkg/core/pap/obligation/event"

type AnonymousUserContext struct {
	AttributeIDs   map[int64]struct{}
	AttributeNames map[string]struct{}
	Process        string
}

func AnonymousUserByIDs(attributeIDs map[int64]struct{}) AnonymousUserContext {
	return AnonymousUserContext{AttributeIDs: attributeIDs}
}

func AnonymousUserByIDsWithProcess(attributeIDs map[int64]struct{}, process string) AnonymousUserContext {
	return AnonymousUserContext{AttributeIDs: attributeIDs, Process: process}
}

func AnonymousUserByNames(attributeNames map[string]struct{}) AnonymousUserContext {
	return AnonymousUserContext{AttributeNames: attributeNames}
}

func AnonymousUserByNamesWithProcess(attributeNames map[string]struct{}, process string) AnonymousUserContext {
	return AnonymousUserContext{AttributeNames: attributeNames, Process: process}
}

func (c AnonymousUserContext) GetProcess() string {
	return c.Process
}

func (c AnonymousUserContext) ResolveNodeIDs(nodeLookup NodeLookup) ([]int64, error) {
	if c.AttributeIDs != nil {
		ids := make([]int64, 0, len(c.AttributeIDs))
		for id := range c.AttributeIDs {
			ids = append(ids, id)
		}
		return ids, nil
	}

	ids := make([]int64, 0, len(c.AttributeNames))
	for name := range c.AttributeNames {
		node, err := nodeLookup.GetNodeByName(name)
		if err != nil {
			return nil, err
		}
		ids = append(ids, node.GetID())
	}
	return ids, nil
}

func (c AnonymousUserContext) ToEventContextUser(lookup NodeLookup) (event.EventContextUser, error) {
	if c.AttributeNames != nil {
		names := make([]string, 0, len(c.AttributeNames))
		for name := range c.AttributeNames {
			names = append(names, name)
		}
		return event.NewEventContextAttrsUser(names, c.Process), nil
	}

	names := make([]string, 0, len(c.AttributeIDs))
	for id := range c.AttributeIDs {
		node, err := lookup.GetNodeByID(id)
		if err != nil {
			return event.EventContextUser{}, err
		}
		names = append(names, node.GetName())
	}
	return event.NewEventContextAttrsUser(names, c.Process), nil
}

func (c AnonymousUserContext) String() string {
	return "{anonymous user}"
}

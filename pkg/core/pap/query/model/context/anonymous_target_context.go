package context

type AnonymousTargetContext struct {
	AttributeIDs   map[int64]struct{}
	AttributeNames map[string]struct{}
}

func AnonymousTargetByIDs(attributeIDs map[int64]struct{}) AnonymousTargetContext {
	return AnonymousTargetContext{AttributeIDs: attributeIDs}
}

func AnonymousTargetByNames(attributeNames map[string]struct{}) AnonymousTargetContext {
	return AnonymousTargetContext{AttributeNames: attributeNames}
}

func (c AnonymousTargetContext) ResolveNodeIDs(nodeLookup NodeLookup) ([]int64, error) {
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

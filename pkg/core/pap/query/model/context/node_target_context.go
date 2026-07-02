package context

type NodeTargetContext struct {
	ID   int64
	Name string
}

func TargetNodeByID(id int64) NodeTargetContext {
	return NodeTargetContext{ID: id}
}

func TargetNodeByName(name string) NodeTargetContext {
	return NodeTargetContext{ID: -1, Name: name}
}

func (c NodeTargetContext) ResolveNodeIDs(nodeLookup NodeLookup) ([]int64, error) {
	if c.Name == "" {
		return []int64{c.ID}, nil
	}
	node, err := nodeLookup.GetNodeByName(c.Name)
	if err != nil {
		return nil, err
	}
	return []int64{node.GetID()}, nil
}

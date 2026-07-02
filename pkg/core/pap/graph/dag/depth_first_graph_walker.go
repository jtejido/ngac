package dag

type DepthFirstGraphWalker struct {
	GraphWalker
}

func NewDepthFirstGraphWalker(adjacencyRetriever AdjacencyRetriever) *DepthFirstGraphWalker {
	return &DepthFirstGraphWalker{GraphWalker: NewGraphWalker(adjacencyRetriever)}
}

func (g *DepthFirstGraphWalker) WithVisitor(visitor Visitor) *DepthFirstGraphWalker {
	g.GraphWalker.WithVisitor(visitor)
	return g
}

func (g *DepthFirstGraphWalker) WithPropagator(propagator Propagator) *DepthFirstGraphWalker {
	g.GraphWalker.WithPropagator(propagator)
	return g
}

func (g *DepthFirstGraphWalker) WithAllPathShortCircuit(shortCircuit ShortCircuit) *DepthFirstGraphWalker {
	g.GraphWalker.WithAllPathShortCircuit(shortCircuit)
	return g
}

func (g *DepthFirstGraphWalker) WithSinglePathShortCircuit(shortCircuit ShortCircuit) *DepthFirstGraphWalker {
	g.GraphWalker.WithSinglePathShortCircuit(shortCircuit)
	return g
}

func (g *DepthFirstGraphWalker) Walk(start int64) error {
	_, err := g.walkInternal(start)
	return err
}

func (g *DepthFirstGraphWalker) walkInternal(start int64) (int, error) {
	if ok, err := g.allPathsShortCircuit(start); err != nil {
		return walkReturn, err
	} else if ok {
		if err := g.visitor(start); err != nil {
			return walkReturn, err
		}
		return walkReturn, nil
	}

	if ok, err := g.singlePathShortCircuit(start); err != nil {
		return walkReturn, err
	} else if ok {
		if err := g.visitor(start); err != nil {
			return walkContinue, err
		}
		return walkContinue, nil
	}

	nodes, err := g.adjacencyRetriever(start)
	if err != nil {
		return walkReturn, err
	}
	ret := walkProceed
	for _, n := range nodes {
		i, err := g.walkInternal(n)
		if err != nil {
			return walkReturn, err
		}
		if err := g.propagator(n, start); err != nil {
			return walkReturn, err
		}
		if i == walkReturn {
			ret = i
			break
		}
	}

	if err := g.visitor(start); err != nil {
		return walkReturn, err
	}
	return ret, nil
}

const (
	walkProceed = iota
	walkContinue
	walkReturn
)

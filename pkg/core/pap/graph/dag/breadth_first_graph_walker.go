package dag

type BreadthFirstGraphWalker struct {
	GraphWalker
}

func NewBreadthFirstGraphWalker(adjacencyRetriever AdjacencyRetriever) *BreadthFirstGraphWalker {
	return &BreadthFirstGraphWalker{GraphWalker: NewGraphWalker(adjacencyRetriever)}
}

func (g *BreadthFirstGraphWalker) WithVisitor(visitor Visitor) *BreadthFirstGraphWalker {
	g.GraphWalker.WithVisitor(visitor)
	return g
}

func (g *BreadthFirstGraphWalker) WithPropagator(propagator Propagator) *BreadthFirstGraphWalker {
	g.GraphWalker.WithPropagator(propagator)
	return g
}

func (g *BreadthFirstGraphWalker) WithAllPathShortCircuit(shortCircuit ShortCircuit) *BreadthFirstGraphWalker {
	g.GraphWalker.WithAllPathShortCircuit(shortCircuit)
	return g
}

func (g *BreadthFirstGraphWalker) WithSinglePathShortCircuit(shortCircuit ShortCircuit) *BreadthFirstGraphWalker {
	g.GraphWalker.WithSinglePathShortCircuit(shortCircuit)
	return g
}

func (g *BreadthFirstGraphWalker) Walk(start int64) error {
	if err := g.visitor(start); err != nil {
		return err
	}
	if ok, err := g.allPathsShortCircuit(start); err != nil {
		return err
	} else if ok {
		return nil
	}
	if ok, err := g.singlePathShortCircuit(start); err != nil {
		return err
	} else if ok {
		return nil
	}
	_, err := g.walkInternal(start)
	return err
}

func (g *BreadthFirstGraphWalker) walkInternal(start int64) (bool, error) {
	nextLevel, err := g.adjacencyRetriever(start)
	if err != nil {
		return false, err
	}
	skip := map[int64]struct{}{}
	for _, n := range nextLevel {
		if err := g.visitor(n); err != nil {
			return false, err
		}
		if ok, err := g.allPathsShortCircuit(n); err != nil {
			return false, err
		} else if ok {
			return true, nil
		}
		if ok, err := g.singlePathShortCircuit(n); err != nil {
			return false, err
		} else if ok {
			skip[n] = struct{}{}
			continue
		}
		if err := g.propagator(n, start); err != nil {
			return false, err
		}
	}
	for _, n := range nextLevel {
		if _, ok := skip[n]; ok {
			continue
		}
		done, err := g.walkInternal(n)
		if err != nil {
			return false, err
		}
		if done {
			return true, nil
		}
	}
	return false, nil
}

package dag

import policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"

type GraphWalker struct {
	adjacencyRetriever     AdjacencyRetriever
	visitor                Visitor
	propagator             Propagator
	allPathsShortCircuit   ShortCircuit
	singlePathShortCircuit ShortCircuit
}

func NewGraphWalker(adjacencyRetriever AdjacencyRetriever) GraphWalker {
	return GraphWalker{
		adjacencyRetriever:     adjacencyRetriever,
		visitor:                NoopVisitor,
		propagator:             NoopPropagator,
		allPathsShortCircuit:   NoopShortCircuit,
		singlePathShortCircuit: NoopShortCircuit,
	}
}

func (g *GraphWalker) WithAdjacencyRetriever(adjacencyRetriever AdjacencyRetriever) *GraphWalker {
	g.adjacencyRetriever = adjacencyRetriever
	return g
}

func (g *GraphWalker) WithVisitor(visitor Visitor) *GraphWalker {
	if visitor == nil {
		visitor = NoopVisitor
	}
	g.visitor = visitor
	return g
}

func (g *GraphWalker) WithPropagator(propagator Propagator) *GraphWalker {
	if propagator == nil {
		propagator = NoopPropagator
	}
	g.propagator = propagator
	return g
}

func (g *GraphWalker) WithAllPathShortCircuit(shortCircuit ShortCircuit) *GraphWalker {
	if shortCircuit == nil {
		shortCircuit = NoopShortCircuit
	}
	g.allPathsShortCircuit = shortCircuit
	return g
}

func (g *GraphWalker) WithSinglePathShortCircuit(shortCircuit ShortCircuit) *GraphWalker {
	if shortCircuit == nil {
		shortCircuit = NoopShortCircuit
	}
	g.singlePathShortCircuit = shortCircuit
	return g
}

func WalkUserContext(g interface{ Walk(int64) error }, userContext policyctx.UserContext, nodeLookup policyctx.NodeLookup) error {
	ids, err := userContext.ResolveNodeIDs(nodeLookup)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := g.Walk(id); err != nil {
			return err
		}
	}
	return nil
}

func WalkTargetContext(g interface{ Walk(int64) error }, targetContext policyctx.TargetContext, nodeLookup policyctx.NodeLookup) error {
	ids, err := targetContext.ResolveNodeIDs(nodeLookup)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := g.Walk(id); err != nil {
			return err
		}
	}
	return nil
}

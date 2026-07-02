package dag_test

import (
	"slices"
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/graph/dag"
)

func TestBreadthFirstGraphWalker(t *testing.T) {
	pap, ids := setupWalkerPolicy(t)

	t.Run("Walk", func(t *testing.T) {
		visited := make([]int64, 0)
		bfs := dag.NewBreadthFirstGraphWalker(pap.Query().Graph().GetAdjacentAscendants).
			WithVisitor(func(nodeID int64) error {
				visited = append(visited, nodeID)
				return nil
			})
		if err := bfs.Walk(ids.pc1); err != nil {
			t.Fatalf("walk: %v", err)
		}

		expected := []int64{ids.pc1, ids.oa1, ids.oa11, ids.oa12, ids.oa111, ids.oa112, ids.oa113, ids.oa121, ids.oa122, ids.oa123}
		assertSameMembers(t, expected, visited)
	})

	t.Run("AllPathsShortCircuit", func(t *testing.T) {
		visited := make([]int64, 0)
		bfs := dag.NewBreadthFirstGraphWalker(pap.Query().Graph().GetAdjacentAscendants).
			WithVisitor(func(nodeID int64) error {
				visited = append(visited, nodeID)
				return nil
			}).
			WithAllPathShortCircuit(func(nodeID int64) (bool, error) {
				return nodeID == ids.oa12, nil
			})
		if err := bfs.Walk(ids.pc1); err != nil {
			t.Fatalf("walk all paths short circuit first: %v", err)
		}
		assertContainsAll(t, visited, []int64{ids.pc1, ids.oa1, ids.oa12})

		visited = visited[:0]
		bfs = dag.NewBreadthFirstGraphWalker(pap.Query().Graph().GetAdjacentAscendants).
			WithVisitor(func(nodeID int64) error {
				visited = append(visited, nodeID)
				return nil
			}).
			WithAllPathShortCircuit(func(nodeID int64) (bool, error) {
				return nodeID == ids.oa11, nil
			})
		if err := bfs.Walk(ids.pc1); err != nil {
			t.Fatalf("walk all paths short circuit second: %v", err)
		}
		assertContainsAll(t, visited, []int64{ids.pc1, ids.oa1, ids.oa11})
		assertNotContainsAll(t, visited, []int64{ids.oa111, ids.oa112, ids.oa113, ids.oa121, ids.oa122, ids.oa123})
	})

	t.Run("SinglePathShortCircuit", func(t *testing.T) {
		visited := make([]int64, 0)
		bfs := dag.NewBreadthFirstGraphWalker(pap.Query().Graph().GetAdjacentAscendants).
			WithVisitor(func(nodeID int64) error {
				visited = append(visited, nodeID)
				return nil
			}).
			WithSinglePathShortCircuit(func(nodeID int64) (bool, error) {
				return nodeID == ids.oa11, nil
			})
		if err := bfs.Walk(ids.pc1); err != nil {
			t.Fatalf("walk single path short circuit: %v", err)
		}

		assertContainsAll(t, visited, []int64{ids.pc1, ids.oa1, ids.oa11, ids.oa12, ids.oa121, ids.oa122, ids.oa123})
		assertNotContainsAll(t, visited, []int64{ids.oa111, ids.oa112, ids.oa113})
	})
}

func assertContainsAll(t *testing.T, actual, expected []int64) {
	t.Helper()
	for _, id := range expected {
		if !slices.Contains(actual, id) {
			t.Fatalf("expected %d in %v", id, actual)
		}
	}
}

func assertNotContainsAll(t *testing.T, actual, forbidden []int64) {
	t.Helper()
	allFound := true
	for _, id := range forbidden {
		if !slices.Contains(actual, id) {
			allFound = false
			break
		}
	}
	if allFound {
		t.Fatalf("did not expect all of %v in %v", forbidden, actual)
	}
}

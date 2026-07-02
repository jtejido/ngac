package dag_test

import (
	"slices"
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestDepthFirstGraphWalker(t *testing.T) {
	pap, ids := setupWalkerPolicy(t)

	t.Run("Walk", func(t *testing.T) {
		visited := make([]int64, 0)
		dfs := dag.NewDepthFirstGraphWalker(pap.Query().Graph().GetAdjacentAscendants).
			WithVisitor(func(nodeID int64) error {
				visited = append(visited, nodeID)
				return nil
			})
		if err := dfs.Walk(ids.pc1); err != nil {
			t.Fatalf("walk: %v", err)
		}

		expected := []int64{ids.oa111, ids.oa112, ids.oa113, ids.oa11, ids.oa121, ids.oa122, ids.oa123, ids.oa12, ids.oa1, ids.pc1}
		assertSameMembers(t, expected, visited)
	})

	t.Run("AllPathsShortCircuit", func(t *testing.T) {
		visited := make([]int64, 0)
		dfs := dag.NewDepthFirstGraphWalker(pap.Query().Graph().GetAdjacentAscendants).
			WithVisitor(func(nodeID int64) error {
				visited = append(visited, nodeID)
				return nil
			}).
			WithAllPathShortCircuit(func(nodeID int64) (bool, error) {
				return nodeID == ids.oa121, nil
			})
		if err := dfs.Walk(ids.pc1); err != nil {
			t.Fatalf("walk all path short circuit: %v", err)
		}

		expected := []int64{ids.oa111, ids.oa112, ids.oa113, ids.oa11, ids.oa121, ids.oa12, ids.oa1, ids.pc1}
		assertSameMembers(t, expected, visited)
	})

	t.Run("SinglePathShortCircuit", func(t *testing.T) {
		visited := make([]int64, 0)
		dfs := dag.NewDepthFirstGraphWalker(pap.Query().Graph().GetAdjacentAscendants).
			WithVisitor(func(nodeID int64) error {
				visited = append(visited, nodeID)
				return nil
			}).
			WithSinglePathShortCircuit(func(nodeID int64) (bool, error) {
				return nodeID == ids.oa11, nil
			})
		if err := dfs.Walk(ids.pc1); err != nil {
			t.Fatalf("walk single path short circuit: %v", err)
		}

		expected := []int64{ids.oa11, ids.oa121, ids.oa122, ids.oa123, ids.oa12, ids.oa1, ids.pc1}
		assertSameMembers(t, expected, visited)
	})
}

type walkerIDs struct {
	pc1   int64
	oa1   int64
	oa11  int64
	oa111 int64
	oa112 int64
	oa113 int64
	oa12  int64
	oa121 int64
	oa122 int64
	oa123 int64
}

func setupWalkerPolicy(t *testing.T) (*util.TestPAP, walkerIDs) {
	t.Helper()

	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("new test pap: %v", err)
	}

	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("create pc1: %v", err)
	}
	oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	if err != nil {
		t.Fatalf("create oa1: %v", err)
	}
	oa11, err := pap.Modify().Graph().CreateObjectAttribute("oa1-1", []int64{oa1})
	if err != nil {
		t.Fatalf("create oa1-1: %v", err)
	}
	oa111, err := pap.Modify().Graph().CreateObjectAttribute("oa1-1-1", []int64{oa11})
	if err != nil {
		t.Fatalf("create oa1-1-1: %v", err)
	}
	oa112, err := pap.Modify().Graph().CreateObjectAttribute("oa1-1-2", []int64{oa11})
	if err != nil {
		t.Fatalf("create oa1-1-2: %v", err)
	}
	oa113, err := pap.Modify().Graph().CreateObjectAttribute("oa1-1-3", []int64{oa11})
	if err != nil {
		t.Fatalf("create oa1-1-3: %v", err)
	}
	oa12, err := pap.Modify().Graph().CreateObjectAttribute("oa1-2", []int64{oa1})
	if err != nil {
		t.Fatalf("create oa1-2: %v", err)
	}
	oa121, err := pap.Modify().Graph().CreateObjectAttribute("oa1-2-1", []int64{oa12})
	if err != nil {
		t.Fatalf("create oa1-2-1: %v", err)
	}
	oa122, err := pap.Modify().Graph().CreateObjectAttribute("oa1-2-2", []int64{oa12})
	if err != nil {
		t.Fatalf("create oa1-2-2: %v", err)
	}
	oa123, err := pap.Modify().Graph().CreateObjectAttribute("oa1-2-3", []int64{oa12})
	if err != nil {
		t.Fatalf("create oa1-2-3: %v", err)
	}

	return pap, walkerIDs{
		pc1:   pc1,
		oa1:   oa1,
		oa11:  oa11,
		oa111: oa111,
		oa112: oa112,
		oa113: oa113,
		oa12:  oa12,
		oa121: oa121,
		oa122: oa122,
		oa123: oa123,
	}
}

func assertSameMembers(t *testing.T, expected, actual []int64) {
	t.Helper()
	for _, id := range expected {
		if !slices.Contains(actual, id) {
			t.Fatalf("expected %d in %v", id, actual)
		}
	}
	for _, id := range actual {
		if !slices.Contains(expected, id) {
			t.Fatalf("unexpected %d in %v", id, actual)
		}
	}
}

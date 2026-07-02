package testsuite

import (
	"slices"
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
	"github.com/jtejido/ngac/pkg/core/util"
)

func RunGraphQuerierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("NodeExists", func(t *testing.T) {
		pap := newPAP(t)
		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		requireNoErr(t, err)
		_, err = pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		requireNoErr(t, err)

		requireGraphNodeExistsByName(t, pap, "pc1", true)
		requireGraphNodeExistsByName(t, pap, "ua1", true)
		requireGraphNodeExistsByName(t, pap, "pc2", false)
	})

	t.Run("GetNodeByNameNodeDoesNotExist", func(t *testing.T) {
		pap := newPAP(t)
		_, err := pap.Query().Graph().GetNodeByName("pc1")
		requireErrorAs[*exception.NodeDoesNotExistException](t, err)
	})

	t.Run("GetNodeByNamePolicyClass", func(t *testing.T) {
		pap := newPAP(t)
		pc1ID, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		requireNoErr(t, err)
		requireNoErr(t, pap.Modify().Graph().SetNodeProperties(pc1ID, commonnode.ToProperties("k", "v")))

		pc1, err := pap.Query().Graph().GetNodeByName("pc1")
		requireNoErr(t, err)
		if pc1.GetName() != "pc1" {
			t.Fatalf("expected name pc1, got %q", pc1.GetName())
		}
		if pc1.GetType() != commonnode.PC {
			t.Fatalf("expected type %v, got %v", commonnode.PC, pc1.GetType())
		}
		if pc1.GetProperties()["k"] != "v" {
			t.Fatalf("expected property k=v, got %v", pc1.GetProperties())
		}
	})

	t.Run("GetNodeByNameObjectAttribute", func(t *testing.T) {
		pap := newPAP(t)
		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		requireNoErr(t, err)
		oa1ID, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErr(t, err)
		requireNoErr(t, pap.Modify().Graph().SetNodeProperties(oa1ID, commonnode.ToProperties("k", "v")))

		oa1, err := pap.Query().Graph().GetNodeByName("oa1")
		requireNoErr(t, err)
		if oa1.GetName() != "oa1" {
			t.Fatalf("expected name oa1, got %q", oa1.GetName())
		}
		if oa1.GetType() != commonnode.OA {
			t.Fatalf("expected type %v, got %v", commonnode.OA, oa1.GetType())
		}
		if oa1.GetProperties()["k"] != "v" {
			t.Fatalf("expected property k=v, got %v", oa1.GetProperties())
		}
	})

	t.Run("Search", func(t *testing.T) {
		pap := newPAP(t)
		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		requireNoErr(t, err)
		oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErr(t, err)
		requireNoErr(t, pap.Modify().Graph().SetNodeProperties(oa1, commonnode.ToProperties("namespace", "test")))
		oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		requireNoErr(t, err)
		requireNoErr(t, pap.Modify().Graph().SetNodeProperties(oa2, commonnode.ToProperties("key1", "value1")))
		oa3, err := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1})
		requireNoErr(t, err)
		requireNoErr(t, pap.Modify().Graph().SetNodeProperties(oa3, commonnode.ToProperties("key1", "value1", "key2", "value2")))

		nodes, err := pap.Query().Graph().Search(commonnode.OA, commonnode.NoProperties)
		requireNoErr(t, err)
		if len(nodes) != 9 {
			t.Fatalf("expected 9 OA nodes, got %d", len(nodes))
		}

		nodes, err = pap.Query().Graph().Search(commonnode.ANY, commonnode.ToProperties("key1", "value1"))
		requireNoErr(t, err)
		if len(nodes) != 2 {
			t.Fatalf("expected 2 nodes, got %d", len(nodes))
		}

		nodes, err = pap.Query().Graph().Search(commonnode.ANY, commonnode.ToProperties("namespace", "test"))
		requireNoErr(t, err)
		if len(nodes) != 1 {
			t.Fatalf("expected 1 node, got %d", len(nodes))
		}

		requireGraphSearchCount(t, pap, commonnode.OA, commonnode.ToProperties("namespace", "test"), 1)
		requireGraphSearchCount(t, pap, commonnode.OA, commonnode.ToProperties("key1", "value1"), 2)
		requireGraphSearchCount(t, pap, commonnode.OA, commonnode.ToProperties("key1", commonnode.Wildcard), 2)
		requireGraphSearchCount(t, pap, commonnode.OA, commonnode.ToProperties("key1", "value1", "key2", "value2"), 1)
		requireGraphSearchCount(t, pap, commonnode.OA, commonnode.ToProperties("key1", "value1", "key2", commonnode.Wildcard), 1)
		requireGraphSearchCount(t, pap, commonnode.OA, commonnode.ToProperties("key1", "value1", "key2", "no_value"), 0)
		requireGraphSearchCount(t, pap, commonnode.ANY, commonnode.NoProperties, 11)
	})

	t.Run("GetPolicyClasses", func(t *testing.T) {
		pap := newPAP(t)
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		pc3, _ := pap.Modify().Graph().CreatePolicyClass("pc3")

		pcs, err := pap.Query().Graph().GetPolicyClasses()
		requireNoErr(t, err)
		requireGraphContainsAllIDs(t, pcs, []int64{pc1, pc2, pc3})
	})

	t.Run("GetAdjacentAscendantsNodeDoesNotExist", func(t *testing.T) {
		pap := newPAP(t)
		_, err := pap.Query().Graph().GetAdjacentAscendants(-99)
		requireErrorAs[*exception.NodeDoesNotExistException](t, err)
	})

	t.Run("GetAdjacentAscendants", func(t *testing.T) {
		pap := newPAP(t)
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1})

		ascendants, err := pap.Query().Graph().GetAdjacentAscendants(pc1)
		requireNoErr(t, err)
		requireGraphContainsAllIDs(t, ascendants, []int64{oa1, oa2, oa3})
	})

	t.Run("GetAdjacentDescendantsNodeDoesNotExist", func(t *testing.T) {
		pap := newPAP(t)
		_, err := pap.Query().Graph().GetAdjacentDescendants(-99)
		requireErrorAs[*exception.NodeDoesNotExistException](t, err)
	})

	t.Run("GetAdjacentDescendants", func(t *testing.T) {
		pap := newPAP(t)
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		requireNoErr(t, pap.Modify().Graph().Assign(o1, []int64{oa2}))
		requireNoErr(t, pap.Modify().Graph().Assign(o1, []int64{oa3}))

		descendants, err := pap.Query().Graph().GetAdjacentDescendants(o1)
		requireNoErr(t, err)
		requireGraphContainsAllIDs(t, descendants, []int64{oa1, oa2, oa3})
	})

	t.Run("GetAssociationsWithSourceNodeDoesNotExist", func(t *testing.T) {
		pap := newPAP(t)
		_, err := pap.Query().Graph().GetAssociationsWithSource(-99)
		requireErrorAs[*exception.NodeDoesNotExistException](t, err)
	})

	t.Run("GetAssociationsWithSource", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
		requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read", "write")))

		assocs, err := pap.Query().Graph().GetAssociationsWithSource(ua1)
		requireNoErr(t, err)
		if len(assocs) != 2 {
			t.Fatalf("expected 2 associations, got %d", len(assocs))
		}
		for _, assoc := range assocs {
			switch assoc.Target() {
			case util.ID("oa1"):
				requireGraphEqualARSet(t, accessright.New("read"), assoc.AccessRightSet())
			case util.ID("oa2"):
				requireGraphEqualARSet(t, accessright.New("read", "write"), assoc.AccessRightSet())
			default:
				t.Fatalf("unexpected association target %d", assoc.Target())
			}
		}
	})

	t.Run("GetAssociationsWithTargetNodeDoesNotExist", func(t *testing.T) {
		pap := newPAP(t)
		_, err := pap.Query().Graph().GetAssociationsWithTarget(0)
		requireErrorAs[*exception.NodeDoesNotExistException](t, err)
	})

	t.Run("GetAssociationsWithTarget", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
		requireNoErr(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("read", "write")))

		assocs, err := pap.Query().Graph().GetAssociationsWithTarget(oa1)
		requireNoErr(t, err)
		if len(assocs) != 2 {
			t.Fatalf("expected 2 associations, got %d", len(assocs))
		}
		for _, assoc := range assocs {
			switch assoc.Source() {
			case util.ID("ua1"):
				requireGraphEqualARSet(t, accessright.New("read"), assoc.AccessRightSet())
			case util.ID("ua2"):
				requireGraphEqualARSet(t, accessright.New("read", "write"), assoc.AccessRightSet())
			default:
				t.Fatalf("unexpected association source %d", assoc.Source())
			}
		}
	})

	t.Run("GetAttributeDescendants", func(t *testing.T) {
		pap := newPAP(t)
		ids := setupGraphMultiPCHierarchy(t, pap)

		conts, err := pap.Query().Graph().GetAttributeDescendants(ids["o1"])
		requireNoErr(t, err)
		requireGraphSameIDSet(t, conts, []int64{ids["oa3"], ids["oa2"], ids["oa1"], ids["oa6"], ids["oa5"]})
	})

	t.Run("GetPolicyClassDescendants", func(t *testing.T) {
		pap := newPAP(t)
		ids := setupGraphMultiPCHierarchy(t, pap)

		pcs, err := pap.Query().Graph().GetPolicyClassDescendants(ids["o1"])
		requireNoErr(t, err)
		requireGraphSameIDSet(t, pcs, []int64{ids["pc1"], ids["pc2"]})
	})

	t.Run("IsAscendant", func(t *testing.T) {
		pap := newPAP(t)
		ids := setupGraphMultiPCHierarchy(t, pap)
		o1 := ids["o1"]

		requireGraphIsAscendant(t, pap, o1, o1, true)
		requireGraphIsAscendant(t, pap, o1, ids["oa1"], true)
		requireGraphIsAscendant(t, pap, o1, ids["oa2"], true)
		requireGraphIsAscendant(t, pap, o1, ids["oa3"], true)
		requireGraphIsAscendant(t, pap, o1, ids["pc1"], true)
		requireGraphIsAscendant(t, pap, o1, ids["pc2"], true)
		requireGraphIsAscendant(t, pap, o1, ids["pc3"], false)
	})

	t.Run("IsDescendant", func(t *testing.T) {
		pap := newPAP(t)
		ids := setupGraphMultiPCHierarchy(t, pap)
		o1 := ids["o1"]

		requireGraphIsDescendant(t, pap, o1, o1, true)
		requireGraphIsDescendant(t, pap, o1, ids["oa1"], true)
		requireGraphIsDescendant(t, pap, o1, ids["oa2"], true)
		requireGraphIsDescendant(t, pap, o1, ids["oa3"], true)
		requireGraphIsDescendant(t, pap, o1, ids["pc1"], true)
		requireGraphIsDescendant(t, pap, o1, ids["pc2"], true)
		requireGraphIsDescendant(t, pap, o1, ids["pc3"], false)
	})

	t.Run("GetAscendantSubgraph", func(t *testing.T) {
		pap := newPAP(t)
		ids := setupGraphMultiPCHierarchy(t, pap)

		actual, err := pap.Query().Graph().GetAscendantSubgraph(ids["pc1"])
		requireNoErr(t, err)

		expected := subgraph.NewSubgraph(
			newGraphNode("pc1", commonnode.PC),
			[]subgraph.Subgraph{
				subgraph.NewSubgraph(
					newGraphNode("oa1", commonnode.OA),
					[]subgraph.Subgraph{
						subgraph.NewSubgraph(
							newGraphNode("oa2", commonnode.OA),
							[]subgraph.Subgraph{
								subgraph.NewSubgraph(
									newGraphNode("oa3", commonnode.OA),
									[]subgraph.Subgraph{
										subgraph.NewSubgraph(newGraphNode("o1", commonnode.O), nil),
									},
								),
							},
						),
					},
				),
				subgraph.NewSubgraph(newGraphNode("oa4", commonnode.OA), nil),
			},
		)
		if !graphSubgraphEquals(expected, actual) {
			t.Fatalf("unexpected ascendant subgraph: got %v", actual)
		}
	})

	t.Run("GetDescendantSubgraph", func(t *testing.T) {
		pap := newPAP(t)
		ids := setupGraphMultiPCHierarchy(t, pap)

		actual, err := pap.Query().Graph().GetDescendantSubgraph(ids["o1"])
		requireNoErr(t, err)

		expected := subgraph.NewSubgraph(
			newGraphNode("o1", commonnode.O),
			[]subgraph.Subgraph{
				subgraph.NewSubgraph(
					newGraphNode("oa3", commonnode.OA),
					[]subgraph.Subgraph{
						subgraph.NewSubgraph(
							newGraphNode("oa2", commonnode.OA),
							[]subgraph.Subgraph{
								subgraph.NewSubgraph(
									newGraphNode("oa1", commonnode.OA),
									[]subgraph.Subgraph{
										subgraph.NewSubgraph(newGraphNode("pc1", commonnode.PC), nil),
									},
								),
							},
						),
					},
				),
				subgraph.NewSubgraph(
					newGraphNode("oa6", commonnode.OA),
					[]subgraph.Subgraph{
						subgraph.NewSubgraph(
							newGraphNode("oa5", commonnode.OA),
							[]subgraph.Subgraph{
								subgraph.NewSubgraph(newGraphNode("pc2", commonnode.PC), nil),
							},
						),
					},
				),
			},
		)
		if !graphSubgraphEquals(expected, actual) {
			t.Fatalf("unexpected descendant subgraph: got %v", actual)
		}
	})
}

func requireGraphNodeExistsByName(t *testing.T, pap *corepap.PAP, name string, want bool) {
	t.Helper()
	got, err := pap.Query().Graph().NodeExistsByName(name)
	requireNoErr(t, err)
	if got != want {
		t.Fatalf("NodeExistsByName(%q) = %v, want %v", name, got, want)
	}
}

func requireGraphSearchCount(t *testing.T, pap *corepap.PAP, typ commonnode.NodeType, props map[string]string, want int) {
	t.Helper()
	nodes, err := pap.Query().Graph().Search(typ, props)
	requireNoErr(t, err)
	if len(nodes) != want {
		t.Fatalf("Search(%v, %v) count = %d, want %d", typ, props, len(nodes), want)
	}
}

func requireGraphContainsAllIDs(t *testing.T, actual, expected []int64) {
	t.Helper()
	for _, id := range expected {
		if !slices.Contains(actual, id) {
			t.Fatalf("expected %d in %v", id, actual)
		}
	}
}

func requireGraphSameIDSet(t *testing.T, actual, expected []int64) {
	t.Helper()
	requireGraphContainsAllIDs(t, actual, expected)
	requireGraphContainsAllIDs(t, expected, actual)
}

func requireGraphEqualARSet(t *testing.T, expected, actual accessright.AccessRightSet) {
	t.Helper()
	if len(expected) != len(actual) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
	for accessRight := range expected {
		if !actual.Contains(accessRight) {
			t.Fatalf("expected %q in %v", accessRight, actual)
		}
	}
}

func requireGraphIsAscendant(t *testing.T, pap *corepap.PAP, asc, desc int64, want bool) {
	t.Helper()
	got, err := pap.Query().Graph().IsAscendant(asc, desc)
	requireNoErr(t, err)
	if got != want {
		t.Fatalf("IsAscendant(%d, %d) = %v, want %v", asc, desc, got, want)
	}
}

func requireGraphIsDescendant(t *testing.T, pap *corepap.PAP, asc, desc int64, want bool) {
	t.Helper()
	got, err := pap.Query().Graph().IsDescendant(asc, desc)
	requireNoErr(t, err)
	if got != want {
		t.Fatalf("IsDescendant(%d, %d) = %v, want %v", asc, desc, got, want)
	}
}

func setupGraphMultiPCHierarchy(t *testing.T, pap *corepap.PAP) map[string]int64 {
	t.Helper()
	requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
	ids := map[string]int64{}
	var err error
	ids["pc1"], err = pap.Modify().Graph().CreatePolicyClass("pc1")
	requireNoErr(t, err)
	ids["oa1"], err = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{ids["pc1"]})
	requireNoErr(t, err)
	ids["oa2"], err = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{ids["oa1"]})
	requireNoErr(t, err)
	ids["oa3"], err = pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{ids["oa2"]})
	requireNoErr(t, err)
	ids["oa4"], err = pap.Modify().Graph().CreateObjectAttribute("oa4", []int64{ids["pc1"]})
	requireNoErr(t, err)

	ids["pc2"], err = pap.Modify().Graph().CreatePolicyClass("pc2")
	requireNoErr(t, err)
	ids["oa5"], err = pap.Modify().Graph().CreateObjectAttribute("oa5", []int64{ids["pc2"]})
	requireNoErr(t, err)
	ids["oa6"], err = pap.Modify().Graph().CreateObjectAttribute("oa6", []int64{ids["oa5"]})
	requireNoErr(t, err)

	ids["pc3"], err = pap.Modify().Graph().CreatePolicyClass("pc3")
	requireNoErr(t, err)

	ids["o1"], err = pap.Modify().Graph().CreateObject("o1", []int64{ids["oa3"], ids["oa6"]})
	requireNoErr(t, err)
	return ids
}

func newGraphNode(name string, typ commonnode.NodeType) *commonnode.Node {
	return commonnode.NewNodeBasic(util.ID(name), name, typ)
}

func graphSubgraphEquals(expected, actual subgraph.Subgraph) bool {
	if expected.Node() == nil || actual.Node() == nil {
		return expected.Node() == nil && actual.Node() == nil
	}
	if expected.Node().GetID() != actual.Node().GetID() ||
		expected.Node().GetName() != actual.Node().GetName() ||
		expected.Node().GetType() != actual.Node().GetType() {
		return false
	}

	expectedSubs := expected.Subgraphs()
	actualSubs := actual.Subgraphs()
	if len(expectedSubs) != len(actualSubs) {
		return false
	}

	used := make([]bool, len(actualSubs))
	for _, expectedSub := range expectedSubs {
		found := false
		for i, actualSub := range actualSubs {
			if used[i] {
				continue
			}
			if graphSubgraphEquals(expectedSub, actualSub) {
				used[i] = true
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func requireGraphAssociationEqual(t *testing.T, expected, actual papgraph.Association) {
	t.Helper()
	if expected.Source() != actual.Source() || expected.Target() != actual.Target() {
		t.Fatalf("expected association (%d -> %d), got (%d -> %d)", expected.Source(), expected.Target(), actual.Source(), actual.Target())
	}
	requireGraphEqualARSet(t, expected.AccessRightSet(), actual.AccessRightSet())
}

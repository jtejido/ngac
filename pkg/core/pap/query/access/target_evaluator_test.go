package access_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	access "github.com/jtejido/ngac/pkg/core/pap/query/access"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestTargetEvaluator(t *testing.T) {
	t.Run("EvaluateWithAdjacentDescendantOfPCOnly", func(t *testing.T) {
		pap := newAccessEvaluatorTestPAP(t)
		pc1, oa1 := setupAdminDescendantFixture(t, pap)

		evaluator := access.NewTargetEvaluator(pap.PolicyStore())
		result, err := evaluator.Evaluate(
			access.NewUserDagResult(
				map[int64]accessright.AccessRightSet{
					admin.PMAdminPolicyClasses.NodeID(): accessright.New("admin:graph:assignment:descendant:create"),
				},
				nil,
			),
			policyctx.TargetNodeByID(oa1),
		)
		requireNoErrEvaluator(t, err)
		requirePCMapEqual(t, map[int64]accessright.AccessRightSet{
			pc1: accessright.New("admin:graph:assignment:descendant:create"),
		}, result.PCMap())
	})

	t.Run("EvaluateWithAdjacentDescendantOfPCOnlyWithAssociationToAdminBase", func(t *testing.T) {
		pap := newAccessEvaluatorTestPAP(t)
		pc1, oa1 := setupAdminDescendantFixture(t, pap)

		evaluator := access.NewTargetEvaluator(pap.PolicyStore())
		result, err := evaluator.Evaluate(
			access.NewUserDagResult(
				map[int64]accessright.AccessRightSet{
					admin.PMAdminBaseOA.NodeID(): accessright.New("admin:graph:assignment:descendant:create"),
				},
				nil,
			),
			policyctx.TargetNodeByID(oa1),
		)
		requireNoErrEvaluator(t, err)
		requirePCMapEqual(t, map[int64]accessright.AccessRightSet{
			pc1: accessright.New("admin:graph:assignment:descendant:create"),
		}, result.PCMap())
	})

	t.Run("EvaluateWithAdjacentDescendantOfPCWithOtherAssignments", func(t *testing.T) {
		pap := newAccessEvaluatorTestPAP(t)
		pc1, oa1 := setupAdminDescendantFixture(t, pap)
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		requireNoErrEvaluator(t, pap.Modify().Graph().Assign(oa1, []int64{oa2}))
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{oa2})

		evaluator := access.NewTargetEvaluator(pap.PolicyStore())
		userResult := access.NewUserDagResult(
			map[int64]accessright.AccessRightSet{
				admin.PMAdminBaseOA.NodeID(): accessright.New("admin:graph:assignment:descendant:create"),
				oa2:                          accessright.New("admin:graph:assignment:ascendant:create"),
			},
			nil,
		)

		result, err := evaluator.Evaluate(userResult, policyctx.TargetNodeByID(oa1))
		requireNoErrEvaluator(t, err)
		requirePCMapEqual(t, map[int64]accessright.AccessRightSet{
			pc1: accessright.New("admin:graph:assignment:descendant:create", "admin:graph:assignment:ascendant:create"),
		}, result.PCMap())

		result, err = evaluator.Evaluate(userResult, policyctx.TargetNodeByID(oa3))
		requireNoErrEvaluator(t, err)
		requirePCMapEqual(t, map[int64]accessright.AccessRightSet{
			pc1: accessright.New("admin:graph:assignment:ascendant:create"),
		}, result.PCMap())
	})
}

func newAccessEvaluatorTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func setupAdminDescendantFixture(t *testing.T, pap *util.TestPAP) (int64, int64) {
	t.Helper()
	pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
	ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	_, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	return pc1, oa1
}

func mustNodeID(t *testing.T, pap *util.TestPAP, name string) int64 {
	t.Helper()
	n, err := pap.Query().Graph().GetNodeByName(name)
	if err != nil {
		t.Fatalf("GetNodeByName(%q) error = %v", name, err)
	}
	return n.GetID()
}

func requireNoErrEvaluator(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requirePCMapEqual(t *testing.T, want, got map[int64]accessright.AccessRightSet) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("pc map len = %d, want %d", len(got), len(want))
	}
	for id, wantSet := range want {
		gotSet, ok := got[id]
		if !ok {
			t.Fatalf("missing pc %d in %v", id, got)
		}
		requireAccessRightSetEqual(t, wantSet, gotSet)
	}
}

func requireAccessRightSetEqual(t *testing.T, want, got accessright.AccessRightSet) {
	t.Helper()
	if len(want) != len(got) {
		t.Fatalf("access right set len = %d, want %d (%v vs %v)", len(got), len(want), got, want)
	}
	for value := range want {
		if !got.Contains(value) {
			t.Fatalf("missing access right %q in %v", value, got)
		}
	}
}

func requireTargetDagResultEqual(t *testing.T, want, got access.TargetDagResult) {
	t.Helper()
	requirePCMapEqual(t, want.PCMap(), got.PCMap())
	if len(want.ReachedTargets()) != len(got.ReachedTargets()) {
		t.Fatalf("reached targets len = %d, want %d", len(got.ReachedTargets()), len(want.ReachedTargets()))
	}
	for id := range want.ReachedTargets() {
		if _, ok := got.ReachedTargets()[id]; !ok {
			t.Fatalf("missing reached target %d in %v", id, got.ReachedTargets())
		}
	}
}

func targetDagResultEqual(a, b access.TargetDagResult) bool {
	if len(a.PCMap()) != len(b.PCMap()) || len(a.ReachedTargets()) != len(b.ReachedTargets()) {
		return false
	}
	for id, aSet := range a.PCMap() {
		bSet, ok := b.PCMap()[id]
		if !ok || len(aSet) != len(bSet) {
			return false
		}
		for value := range aSet {
			if !bSet.Contains(value) {
				return false
			}
		}
	}
	for id := range a.ReachedTargets() {
		if _, ok := b.ReachedTargets()[id]; !ok {
			return false
		}
	}
	return true
}

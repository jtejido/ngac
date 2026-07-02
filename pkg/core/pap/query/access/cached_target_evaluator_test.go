package access_test

import (
	"testing"

	commonprohibition "github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	access "github.com/jtejido/ngac/pkg/core/pap/query/access"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestCachedTargetEvaluator(t *testing.T) {
	pap := newAccessEvaluatorTestPAP(t)
	setupCachedTargetEvaluatorFixture(t, pap)

	userDagResult := access.NewUserDagResult(
		map[int64]accessright.AccessRightSet{
			mustNodeID(t, pap, "oa1"):    accessright.New("read", "write"),
			mustNodeID(t, pap, "oa2"):    accessright.New("read"),
			admin.PMAdminBaseOA.NodeID(): accessright.New("admin:graph:assignment:descendant:create"),
		},
		[]accessright.ProhibitionLike{
			commonprohibition.NewNodeProhibition(
				"p1",
				mustNodeID(t, pap, "u1"),
				accessright.New("write"),
				map[int64]struct{}{mustNodeID(t, pap, "oa2"): {}},
				map[int64]struct{}{},
				false,
			),
		},
	)

	alternateUserDagResult := access.NewUserDagResult(
		map[int64]accessright.AccessRightSet{
			mustNodeID(t, pap, "oa1"):    accessright.New("read"),
			admin.PMAdminBaseOA.NodeID(): accessright.New("admin:graph:assignment:descendant:create"),
		},
		nil,
	)

	t.Run("AccuracyAgainstRegularTargetEvaluator", func(t *testing.T) {
		regularEvaluator := access.NewTargetEvaluator(pap.PolicyStore())
		cachedEvaluator := access.NewCachedTargetEvaluator(pap.PolicyStore())
		contexts := []policyctx.TargetContext{
			policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")),
			policyctx.TargetNodeByID(mustNodeID(t, pap, "o2")),
			policyctx.TargetNodeByID(mustNodeID(t, pap, "oa1")),
			policyctx.TargetNodeByID(mustNodeID(t, pap, "oa2")),
		}
		for _, context := range contexts {
			regularResult, err := regularEvaluator.Evaluate(userDagResult, context)
			requireNoErrEvaluator(t, err)
			cachedResult, err := cachedEvaluator.Evaluate(userDagResult, context)
			requireNoErrEvaluator(t, err)
			requireTargetDagResultEqual(t, regularResult, cachedResult)
		}
	})

	t.Run("ConsistentResults", func(t *testing.T) {
		cachedEvaluator := access.NewCachedTargetEvaluator(pap.PolicyStore())
		result1, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		result2, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		result3, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		requireTargetDagResultEqual(t, result1, result2)
		requireTargetDagResultEqual(t, result2, result3)
	})

	t.Run("CacheInvalidatedOnUserDagResultChange", func(t *testing.T) {
		regularEvaluator := access.NewTargetEvaluator(pap.PolicyStore())
		regularResult1, err := regularEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		regularResult2, err := regularEvaluator.Evaluate(alternateUserDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)

		cachedEvaluator := access.NewCachedTargetEvaluator(pap.PolicyStore())
		result1, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		result2, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		requireTargetDagResultEqual(t, result1, result2)

		result3, err := cachedEvaluator.Evaluate(alternateUserDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		requireTargetDagResultEqual(t, regularResult1, result1)
		requireTargetDagResultEqual(t, regularResult2, result3)

		result4, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		requireTargetDagResultEqual(t, result1, result4)
	})

	t.Run("MultipleTargetContextsWithSameUserDagResult", func(t *testing.T) {
		regularEvaluator := access.NewTargetEvaluator(pap.PolicyStore())
		cachedEvaluator := access.NewCachedTargetEvaluator(pap.PolicyStore())
		contexts := []policyctx.TargetContext{
			policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")),
			policyctx.TargetNodeByID(mustNodeID(t, pap, "o2")),
			policyctx.TargetNodeByID(mustNodeID(t, pap, "oa1")),
			policyctx.TargetNodeByID(mustNodeID(t, pap, "oa2")),
			policyctx.TargetNodeByID(mustNodeID(t, pap, "o3")),
		}
		for _, context := range contexts {
			regularResult, err := regularEvaluator.Evaluate(userDagResult, context)
			requireNoErrEvaluator(t, err)
			cachedResult, err := cachedEvaluator.Evaluate(userDagResult, context)
			requireNoErrEvaluator(t, err)
			requireTargetDagResultEqual(t, regularResult, cachedResult)
		}
	})

	t.Run("CacheDoesNotAffectProhibitionResolution", func(t *testing.T) {
		cachedEvaluator := access.NewCachedTargetEvaluator(pap.PolicyStore())
		result1, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o2")))
		requireNoErrEvaluator(t, err)
		result2, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		result3, err := cachedEvaluator.Evaluate(userDagResult, policyctx.TargetNodeByID(mustNodeID(t, pap, "o2")))
		requireNoErrEvaluator(t, err)
		requireTargetDagResultEqual(t, result1, result3)
		if targetDagResultEqual(result1, result2) {
			t.Fatalf("expected different results for o2 and o1, got %v and %v", result1, result2)
		}
	})

	t.Run("EmptyUserDagResult", func(t *testing.T) {
		cachedEvaluator := access.NewCachedTargetEvaluator(pap.PolicyStore())
		result, err := cachedEvaluator.Evaluate(access.NewUserDagResult(map[int64]accessright.AccessRightSet{}, nil), policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		if result.PCMap() == nil {
			t.Fatal("expected non-nil result pc map")
		}
	})

	t.Run("CacheWithUserDagResultDifferences", func(t *testing.T) {
		userWithWriteAccess := access.NewUserDagResult(
			map[int64]accessright.AccessRightSet{
				mustNodeID(t, pap, "oa1"):    accessright.New("read", "write"),
				admin.PMAdminBaseOA.NodeID(): accessright.New("admin:graph:assignment:descendant:create"),
			},
			nil,
		)
		userWithNoAccess := access.NewUserDagResult(map[int64]accessright.AccessRightSet{}, nil)

		cachedEvaluator := access.NewCachedTargetEvaluator(pap.PolicyStore())
		regularEvaluator := access.NewTargetEvaluator(pap.PolicyStore())

		cachedWithAccess, err := cachedEvaluator.Evaluate(userWithWriteAccess, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		regularWithAccess, err := regularEvaluator.Evaluate(userWithWriteAccess, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		cachedNoAccess, err := cachedEvaluator.Evaluate(userWithNoAccess, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		regularNoAccess, err := regularEvaluator.Evaluate(userWithNoAccess, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		requireTargetDagResultEqual(t, regularWithAccess, cachedWithAccess)
		requireTargetDagResultEqual(t, regularNoAccess, cachedNoAccess)

		cachedWithAccessAgain, err := cachedEvaluator.Evaluate(userWithWriteAccess, policyctx.TargetNodeByID(mustNodeID(t, pap, "o1")))
		requireNoErrEvaluator(t, err)
		requireTargetDagResultEqual(t, cachedWithAccess, cachedWithAccessAgain)
	})
}

func setupCachedTargetEvaluatorFixture(t *testing.T, pap *util.TestPAP) {
	t.Helper()
	requireNoErrEvaluator(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
	pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
	pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
	ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
	oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc2})
	_, _ = pap.Modify().Graph().CreateObject("o1", []int64{oa1})
	o2, _ := pap.Modify().Graph().CreateObject("o2", []int64{oa2})
	_, _ = pap.Modify().Graph().CreateObject("o3", []int64{oa3})
	requireNoErrEvaluator(t, pap.Modify().Graph().Assign(oa2, []int64{oa1}))
	requireNoErrEvaluator(t, pap.Modify().Graph().Assign(o2, []int64{oa1}))
	_, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	requireNoErrEvaluator(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
	requireNoErrEvaluator(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read")))
	requireNoErrEvaluator(t, pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New("admin:graph:assignment:descendant:create")))
}

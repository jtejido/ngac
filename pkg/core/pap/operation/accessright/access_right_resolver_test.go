package accessright_test

import (
	"slices"
	"testing"

	commonprohibition "github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	accessquery "github.com/jtejido/ngac/pkg/core/pap/query/access"
)

var resourceOps = accessright.New("read", "write", "execute")

func TestResolvePrivileges(t *testing.T) {
	t.Run("WildcardAllExpansion", func(t *testing.T) {
		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, nil)
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{1: accessright.AccessRightWildcard()},
			map[int64]struct{}{},
		)

		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)

		requireContainsAllSet(t, result, accessright.Wildcard.ResolveAccessRights(resourceOps))
		requireContainsAllSet(t, result, resourceOps)
	})

	t.Run("WildcardResourceExpansion", func(t *testing.T) {
		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, nil)
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{1: accessright.ResourceWildcardAccessRightSet()},
			map[int64]struct{}{},
		)

		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)

		requireEqualSets(t, resourceOps, result)
		if result.Contains(accessright.AdminGraphNodeCreate.String()) {
			t.Fatal("did not expect admin graph node create in resource wildcard expansion")
		}
	})

	t.Run("WildcardAdminExpansion", func(t *testing.T) {
		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, nil)
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{1: accessright.AdminWildcardAccessRightSet()},
			map[int64]struct{}{},
		)

		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)

		requireContainsAllSet(t, result, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
		if result.Contains("read") || result.Contains("write") || result.Contains("execute") {
			t.Fatalf("did not expect resource ops in admin wildcard result: %v", result)
		}
	})

	t.Run("PolicyClassAccessRightsIntersection", func(t *testing.T) {
		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, nil)

		pcMap := map[int64]accessright.AccessRightSet{
			1: accessright.New(
				accessright.AdminGraphNodeCreate.String(),
				accessright.AdminGraphNodeCreate.String(),
				accessright.AdminGraphAssignmentAscendantCreate.String(),
			),
			2: accessright.New(
				accessright.AdminGraphNodeCreate.String(),
				accessright.AdminGraphAssignmentAscendantCreate.String(),
				accessright.AdminGraphAssociationUACreate.String(),
			),
			3: accessright.New(
				accessright.AdminGraphAssignmentAscendantCreate.String(),
				accessright.AdminGraphAssociationUACreate.String(),
				accessright.AdminGraphAssignmentAscendantDelete.String(),
			),
		}

		targetCtx := accessquery.NewTargetDagResult(pcMap, map[int64]struct{}{})
		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)

		expected := accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String())
		requireEqualSets(t, expected, result)
	})

	t.Run("EmptyPolicyClassAccessRights", func(t *testing.T) {
		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, nil)
		pcMap := map[int64]accessright.AccessRightSet{
			1: accessright.New(accessright.AdminGraphNodeCreate.String()),
			2: accessright.New(),
		}

		targetCtx := accessquery.NewTargetDagResult(pcMap, map[int64]struct{}{})
		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)
		if !result.IsEmpty() {
			t.Fatalf("expected empty result, got %v", result)
		}
	})

	t.Run("ProhibitionSatisfactionUnion", func(t *testing.T) {
		prohibition := commonprohibition.NewNodeProhibition(
			"test_prohibition",
			1,
			accessright.New(
				accessright.AdminGraphNodeCreate.String(),
				accessright.AdminGraphAssignmentAscendantCreate.String(),
			),
			map[int64]struct{}{100: {}, 200: {}},
			map[int64]struct{}{},
			false,
		)

		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, []accessright.ProhibitionLike{prohibition})
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{
				1: accessright.New(
					accessright.AdminGraphNodeCreate.String(),
					accessright.AdminGraphAssignmentAscendantCreate.String(),
					accessright.AdminGraphAssociationUACreate.String(),
				),
			},
			map[int64]struct{}{100: {}},
		)

		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)
		expected := accessright.New(accessright.AdminGraphAssociationUACreate.String())
		requireEqualSets(t, expected, result)
	})

	t.Run("ProhibitionSatisfactionIntersection", func(t *testing.T) {
		prohibition := commonprohibition.NewNodeProhibition(
			"test_prohibition",
			1,
			accessright.New(
				accessright.AdminGraphNodeCreate.String(),
				accessright.AdminGraphAssignmentAscendantCreate.String(),
			),
			map[int64]struct{}{100: {}, 200: {}},
			map[int64]struct{}{},
			true,
		)

		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, []accessright.ProhibitionLike{prohibition})
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{
				1: accessright.New(
					accessright.AdminGraphNodeCreate.String(),
					accessright.AdminGraphAssignmentAscendantCreate.String(),
					accessright.AdminGraphAssociationUACreate.String(),
				),
			},
			map[int64]struct{}{100: {}, 200: {}},
		)

		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)
		expected := accessright.New(accessright.AdminGraphAssociationUACreate.String())
		requireEqualSets(t, expected, result)
	})

	t.Run("ProhibitionWithComplementContainers", func(t *testing.T) {
		prohibition := commonprohibition.NewNodeProhibition(
			"test_prohibition",
			1,
			accessright.New(accessright.AdminGraphNodeCreate.String()),
			map[int64]struct{}{},
			map[int64]struct{}{100: {}},
			false,
		)

		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, []accessright.ProhibitionLike{prohibition})
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{
				1: accessright.New(
					accessright.AdminGraphNodeCreate.String(),
					accessright.AdminGraphAssignmentAscendantCreate.String(),
				),
			},
			map[int64]struct{}{200: {}},
		)

		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)
		expected := accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String())
		requireEqualSets(t, expected, result)
	})

	t.Run("ComputeSatisfiedProhibitions", func(t *testing.T) {
		prohibition1 := commonprohibition.NewNodeProhibition(
			"prohibition1",
			1,
			accessright.New(accessright.AdminGraphNodeCreate.String()),
			map[int64]struct{}{100: {}},
			map[int64]struct{}{},
			false,
		)
		prohibition2 := commonprohibition.NewNodeProhibition(
			"prohibition2",
			1,
			accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String()),
			map[int64]struct{}{200: {}},
			map[int64]struct{}{},
			false,
		)

		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, []accessright.ProhibitionLike{prohibition1, prohibition2})
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{
				1: accessright.New(
					accessright.AdminGraphNodeCreate.String(),
					accessright.AdminGraphAssignmentAscendantCreate.String(),
				),
			},
			map[int64]struct{}{100: {}},
		)

		satisfied := accessright.ComputeSatisfiedProhibitions(userCtx, targetCtx)
		if len(satisfied) != 1 {
			t.Fatalf("expected 1 satisfied prohibition, got %d", len(satisfied))
		}
		nodeProhibition, ok := satisfied[0].(*commonprohibition.NodeProhibition)
		if !ok {
			t.Fatalf("expected *NodeProhibition, got %T", satisfied[0])
		}
		if nodeProhibition.Name != "prohibition1" {
			t.Fatalf("expected prohibition1, got %q", nodeProhibition.Name)
		}
	})

	t.Run("DeniedAccessRightsComputation", func(t *testing.T) {
		prohibition := commonprohibition.NewNodeProhibition(
			"test_prohibition",
			1,
			accessright.New(
				accessright.AdminGraphNodeCreate.String(),
				accessright.AdminGraphAssignmentAscendantCreate.String(),
			),
			map[int64]struct{}{100: {}},
			map[int64]struct{}{},
			false,
		)

		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, []accessright.ProhibitionLike{prohibition})
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{
				1: accessright.New(
					accessright.AdminGraphNodeCreate.String(),
					accessright.AdminGraphAssignmentAscendantCreate.String(),
					accessright.AdminGraphAssociationUACreate.String(),
				),
			},
			map[int64]struct{}{100: {}},
		)

		denied := accessright.ResolveDeniedAccessRights(userCtx.Prohibitions(), targetCtx)
		expected := accessright.New(
			accessright.AdminGraphNodeCreate.String(),
			accessright.AdminGraphAssignmentAscendantCreate.String(),
		)
		requireEqualSets(t, expected, denied)
	})

	t.Run("MixedWildcardAndLiteralAccessRights", func(t *testing.T) {
		userCtx := accessquery.NewUserDagResult(map[int64]accessright.AccessRightSet{}, nil)
		targetCtx := accessquery.NewTargetDagResult(
			map[int64]accessright.AccessRightSet{
				1: accessright.New(accessright.AdminGraphWildcard.String(), "read"),
			},
			map[int64]struct{}{},
		)

		result := accessright.ResolvePrivileges(userCtx, targetCtx, resourceOps)
		requireContainsAllSet(t, result, accessright.AdminGraphWildcard.ResolveAccessRights(resourceOps))
		if !result.Contains("read") {
			t.Fatalf("expected read in result %v", result)
		}
	})
}

func requireEqualSets(t *testing.T, expected, actual accessright.AccessRightSet) {
	t.Helper()
	if len(expected) != len(actual) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
	requireContainsAllSet(t, actual, expected)
}

func requireContainsAllSet(t *testing.T, actual, expected accessright.AccessRightSet) {
	t.Helper()
	for accessRight := range expected {
		if !actual.Contains(accessRight) {
			t.Fatalf("expected %q in %v", accessRight, actual)
		}
	}
	for accessRight := range actual {
		if !slices.Contains(setToSlice(expected), accessRight) && len(actual) == len(expected) {
			t.Fatalf("unexpected %q in %v", accessRight, actual)
		}
	}
}

func setToSlice(set accessright.AccessRightSet) []string {
	out := make([]string, 0, len(set))
	for accessRight := range set {
		out = append(out, accessRight)
	}
	return out
}

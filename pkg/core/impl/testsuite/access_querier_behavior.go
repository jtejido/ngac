package testsuite

import (
	"sort"
	"strconv"
	"strings"
	"testing"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	commonprohibition "github.com/jtejido/ngac/pkg/core/common/prohibition"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	explainmodel "github.com/jtejido/ngac/pkg/core/pap/query/model/explain"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/subgraph"
)

func RunAccessQuerierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()
	t.Run("ComputeAdjacentAscendantPrivileges", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		_, _ = pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		_, _ = pap.Modify().Graph().CreateObject("o2", []int64{oa1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))

		got, err := pap.Query().Access().ComputeAdjacentAscendantPrivileges(policyctx.UserNodeByID(u1), oa1)
		requireNoErrAccess(t, err)
		requireNodePrivilegeMap(t, got, map[string]accessright.AccessRightSet{
			"oa2": accessright.New("read", "write"),
			"o1":  accessright.New("read", "write"),
			"o2":  accessright.New("read", "write"),
		})
	})

	t.Run("ComputeAdjacentDescendantPrivileges", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{oa1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa2, oa3})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read", "write")))

		got, err := pap.Query().Access().ComputeAdjacentDescendantPrivileges(policyctx.UserNodeByID(u1), o1)
		requireNoErrAccess(t, err)
		requireNodePrivilegeMap(t, got, map[string]accessright.AccessRightSet{
			"oa2": accessright.New("read", "write"),
			"oa3": accessright.New(),
		})
	})

	t.Run("ComputePersonalObjectSystem", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))

		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa1-1", []int64{oa1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		oa21, _ := pap.Modify().Graph().CreateObjectAttribute("oa2-1", []int64{oa2})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa2-2", []int64{oa2})
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc2})
		oa31, _ := pap.Modify().Graph().CreateObjectAttribute("oa3-1", []int64{oa3})
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa21, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa31, accessright.New("read", "write")))

		got, err := pap.Query().Access().ComputePersonalObjectSystem(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireNodePrivilegeMap(t, got, map[string]accessright.AccessRightSet{
			"oa2":   accessright.New("read", "write"),
			"oa3-1": accessright.New("read", "write"),
		})

		requireNoErrAccess(t, pap.Modify().Graph().Dissociate(ua1, oa2))
		got, err = pap.Query().Access().ComputePersonalObjectSystem(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireNodePrivilegeMap(t, got, map[string]accessright.AccessRightSet{
			"oa2-1": accessright.New("read", "write"),
			"oa3-1": accessright.New("read", "write"),
		})

		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New("read")))
		got, err = pap.Query().Access().ComputePersonalObjectSystem(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireNodePrivilegeMap(t, got, map[string]accessright.AccessRightSet{
			"pc1":      accessright.New("read"),
			"pc2":      accessright.New("read"),
			"PM_ADMIN": accessright.New("read"),
		})
	})

	t.Run("ComputeSubgraphPrivileges", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa2})
		o2, _ := pap.Modify().Graph().CreateObject("o2", []int64{oa2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("write"), map[int64]struct{}{o1: {}}, map[int64]struct{}{}, true))

		got, err := pap.Query().Access().ComputeSubgraphPrivileges(policyctx.UserNodeByID(u1), oa1)
		requireNoErrAccess(t, err)
		requireSubgraphPrivileges(t, got,
			"oa1", accessright.New("read", "write"),
			[]subgraph.SubgraphPrivileges{
				subgraph.NewSubgraphPrivileges(
					commonnode.NewNodeBasic(oa2, "oa2", commonnode.OA),
					accessright.New("read", "write"),
					[]subgraph.SubgraphPrivileges{
						subgraph.NewSubgraphPrivileges(commonnode.NewNodeBasic(o1, "o1", commonnode.O), accessright.New("read"), nil),
						subgraph.NewSubgraphPrivileges(commonnode.NewNodeBasic(o2, "o2", commonnode.O), accessright.New("read", "write"), nil),
					},
				),
			},
		)
	})

	t.Run("DestinationAttributesACLAndCapabilityListDeniedPrivileges", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		u2, _ := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		o2, _ := pap.Modify().Graph().CreateObject("o2", []int64{oa2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("read")))
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, true))

		dest, err := pap.Query().Access().ComputeDestinationAttributes(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, dest, map[int64]accessright.AccessRightSet{
			oa1: accessright.New("read", "write"),
			oa2: accessright.New("read"),
		})

		acl, err := pap.Query().Access().ComputeACL(policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, acl, map[int64]accessright.AccessRightSet{
			u1: accessright.New("read"),
			u2: accessright.New("read"),
		})

		caps, err := pap.Query().Access().ComputeCapabilityList(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, caps, map[int64]accessright.AccessRightSet{
			o1:  accessright.New("read"),
			o2:  accessright.New("read"),
			oa1: accessright.New("read"),
			oa2: accessright.New("read"),
		})

		denied, err := pap.Query().Access().ComputeDeniedPrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("write"), denied)
	})

	t.Run("FindBorderAttributes", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))
		got, err := pap.Query().Access().ComputeDestinationAttributes(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, got, map[int64]accessright.AccessRightSet{
			oa1: accessright.New("read", "write"),
			oa2: accessright.New("read"),
		})
	})

	t.Run("BuildACL", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		u2, _ := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("read")))
		got, err := pap.Query().Access().ComputeACL(policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, got, map[int64]accessright.AccessRightSet{
			u1: accessright.New("read", "write"),
			u2: accessright.New("read"),
		})
	})

	t.Run("BuildCapabilityList", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		o2, _ := pap.Modify().Graph().CreateObject("o2", []int64{oa2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read")))
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, true))
		got, err := pap.Query().Access().ComputeCapabilityList(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, got, map[int64]accessright.AccessRightSet{
			o1:  accessright.New("read"),
			o2:  accessright.New("read"),
			oa1: accessright.New("read"),
			oa2: accessright.New("read"),
		})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New("read")))
		got, err = pap.Query().Access().ComputeCapabilityList(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, got, map[int64]accessright.AccessRightSet{
			o1:                                  accessright.New("read"),
			o2:                                  accessright.New("read"),
			oa1:                                 accessright.New("read"),
			oa2:                                 accessright.New("read"),
			pc1:                                 accessright.New("read"),
			admin.PMAdminPC.NodeID():            accessright.New("read"),
			admin.PMAdminBaseOA.NodeID():        accessright.New("read"),
			admin.PMAdminPolicyClasses.NodeID(): accessright.New("read"),
			admin.PMAdminObligations.NodeID():   accessright.New("read"),
			admin.PMAdminProhibitions.NodeID():  accessright.New("read"),
			admin.PMAdminOperations.NodeID():    accessright.New("read"),
			admin.PMAdminRoutines.NodeID():      accessright.New("read"),
		})
	})

	t.Run("ComputeDeniedPrivileges", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, true))
		got, err := pap.Query().Access().ComputeDeniedPrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("write"), got)
	})

	t.Run("CapabilityListWithAdminExpansion", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		o2, _ := pap.Modify().Graph().CreateObject("o2", []int64{oa2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read")))
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, true))

		got, err := pap.Query().Access().ComputeCapabilityList(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, got, map[int64]accessright.AccessRightSet{
			o1:  accessright.New("read"),
			o2:  accessright.New("read"),
			oa1: accessright.New("read"),
			oa2: accessright.New("read"),
		})

		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New("read")))
		got, err = pap.Query().Access().ComputeCapabilityList(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, got, map[int64]accessright.AccessRightSet{
			o1:                                  accessright.New("read"),
			o2:                                  accessright.New("read"),
			oa1:                                 accessright.New("read"),
			oa2:                                 accessright.New("read"),
			pc1:                                 accessright.New("read"),
			admin.PMAdminPC.NodeID():            accessright.New("read"),
			admin.PMAdminBaseOA.NodeID():        accessright.New("read"),
			admin.PMAdminPolicyClasses.NodeID(): accessright.New("read"),
			admin.PMAdminObligations.NodeID():   accessright.New("read"),
			admin.PMAdminProhibitions.NodeID():  accessright.New("read"),
			admin.PMAdminOperations.NodeID():    accessright.New("read"),
			admin.PMAdminRoutines.NodeID():      accessright.New("read"),
		})
	})

	t.Run("AttributesInUserAndTargetContextsAndNameContexts", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))

		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByName("u1"), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByName("o1"))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByNames(map[string]struct{}{"oa1": {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read", "write"), got)
	})

	t.Run("AttributesInUserAndTargetContexts", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("read"), map[int64]struct{}{o1: {}}, map[int64]struct{}{}, true))
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
		requireNoErrAccess(t, pap.Modify().Prohibitions().DeleteProhibition("p1"))
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("read"), map[int64]struct{}{oa1: {}, oa2: {}}, map[int64]struct{}{}, true))
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)
		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
	})

	t.Run("ComputePrivilegesWithUsernameContext", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		_, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByName("u1"), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read", "write"), got)
	})

	t.Run("ComputePrivilegesWithTargetNameContext", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		_, _ = pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByName("o1"))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read", "write"), got)
	})

	t.Run("ComputePrivilegesWithTargetAttributeNamesContext", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		_, _ = pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByNames(map[string]struct{}{"oa1": {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read", "write"), got)
	})

	t.Run("ComputePrivilegesMultipleOAsInSamePC", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		_, oa1Err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		_ = oa1Err
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1})
		oa1, _ := pap.Query().Graph().GetNodeByName("oa1")
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1.GetID(), accessright.New("read", "write")))
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByNames(map[string]struct{}{"oa1": {}, "oa2": {}, "oa3": {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read", "write"), got)

		requireNoErrAccess(t, pap.Reset())
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ = pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ = pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1ID, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1ID, accessright.New("read", "write")))
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc2})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa4", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa3, accessright.New("read")))
		u1, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByNames(map[string]struct{}{"oa1": {}, "oa2": {}, "oa3": {}, "oa4": {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		requireNoErrAccess(t, pap.Reset())
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ = pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ = pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1ID, _ = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1ID, accessright.New("read", "write")))
		_, _ = pap.Modify().Graph().CreatePolicyClass("pc2")
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc2})
		u1, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByNames(map[string]struct{}{"oa1": {}, "oa2": {}, "oa3": {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)
	})

	t.Run("AttributesInUserAndTargetContextsWithProhibitions", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})

		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("read"), map[int64]struct{}{o1: {}}, map[int64]struct{}{}, true))

		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		requireNoErrAccess(t, pap.Modify().Prohibitions().DeleteProhibition("p1"))
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("read"), map[int64]struct{}{oa1: {}, oa2: {}}, map[int64]struct{}{}, true))

		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)

		got, err = pap.Query().Access().ComputePrivileges(policyctx.AnonymousUserByIDs(map[int64]struct{}{ua1: {}, ua2: {}}), policyctx.AnonymousTargetByIDs(map[int64]struct{}{oa1: {}, oa2: {}}))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
	})

	t.Run("WildcardPermissions", func(t *testing.T) {
		resourceOps := accessright.New("read", "write", "execute")

		t.Run("AllWildcard", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))

			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, resourceOps)
			requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
		})

		t.Run("AdminWildcard", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AdminWildcardAccessRightSet()))

			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
			requireNotContainsAllSet(t, got, resourceOps)
		})

		t.Run("ResourceWildcard", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.ResourceWildcardAccessRightSet()))

			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, resourceOps)
			requireNotContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
		})
	})

	t.Run("Permissions", func(t *testing.T) {
		pap := newPAP(t)
		resourceOps := accessright.New("read", "write", "execute")
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))
		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
		requireContainsAllSet(t, got, resourceOps)
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AdminWildcardAccessRightSet()))
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
		requireNotContainsAllSet(t, got, resourceOps)
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.ResourceWildcardAccessRightSet()))
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireNotContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
		requireContainsAllSet(t, got, resourceOps)
	})

	t.Run("AssociationWithObjectAndProhibitions", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, o1, accessright.New("read")))

		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)

		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("deny1", u1, accessright.New("read"), map[int64]struct{}{o1: {}}, map[int64]struct{}{}, false))
		got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)
	})

	t.Run("AssociationWithObject", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, o1, accessright.New("read")))
		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New("read"), got)
	})

	t.Run("GetAccessibleNodes", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write", "execute")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		o2, _ := pap.Modify().Graph().CreateObject("o2", []int64{oa1})
		o3, _ := pap.Modify().Graph().CreateObject("o3", []int64{oa1})
		arset := accessright.New("read", "write")
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, arset))

		got, err := pap.Query().Access().ComputeCapabilityList(policyctx.UserNodeByID(u1))
		requireNoErrAccess(t, err)
		requireIDPrivilegeMap(t, got, map[int64]accessright.AccessRightSet{
			oa1: arset,
			o1:  arset,
			o2:  arset,
			o3:  arset,
		})
	})

	t.Run("GraphCases", func(t *testing.T) {
		resourceOps := accessright.New("read", "write", "execute")

		t.Run("Graph1", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.New("read", "write"))
		})

		t.Run("Graph3", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.New("read", "write"))
		})

		t.Run("Graph2", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1, pc2})
			ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New(), got)
		})

		t.Run("Graph4", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New("read", "write"), got)
		})

		t.Run("Graph5And6", func(t *testing.T) {
			for _, tc := range []struct {
				name string
				pc1  accessright.AccessRightSet
				pc2  accessright.AccessRightSet
			}{
				{name: "Graph5", pc1: accessright.New("read"), pc2: accessright.New("read", "write")},
				{name: "Graph6", pc1: accessright.New("read", "write"), pc2: accessright.New("read")},
			} {
				t.Run(tc.name, func(t *testing.T) {
					pap := newPAP(t)
					requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
					pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
					pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
					ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
					ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
					u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
					oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
					oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
					o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
					requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, tc.pc1))
					requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, tc.pc2))
					got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
					requireNoErrAccess(t, err)
					if !got.Contains("read") {
						t.Fatalf("expected read in %v", got)
					}
				})
			}
		})

		t.Run("Graph7", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New(), got)
		})

		t.Run("Graph13", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{ua2})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{oa2})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
			if !got.Contains("read") {
				t.Fatalf("expected read in %v", got)
			}
		})

		t.Run("Graph8", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
			requireContainsAllSet(t, got, resourceOps)
		})

		t.Run("Graph9", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("read", "write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
			requireContainsAllSet(t, got, resourceOps)
		})

		t.Run("Graph10", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read", "write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.New("read", "write"))
		})

		t.Run("Graph11", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New(), got)
		})

		t.Run("Graph12", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.New("read", "write"))
		})

		t.Run("Graph14And15", func(t *testing.T) {
			t.Run("Graph14", func(t *testing.T) {
				pap := newPAP(t)
				requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
				pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
				pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
				ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
				ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
				u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
				oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1, pc2})
				o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.AccessRightWildcard()))
				got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
				requireNoErrAccess(t, err)
				requireContainsAllSet(t, got, resourceOps)
				requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
			})
			t.Run("Graph15", func(t *testing.T) {
				pap := newPAP(t)
				requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
				pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
				ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
				ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{ua2})
				u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
				oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
				oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{oa2})
				o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.AccessRightWildcard()))
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))
				got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
				requireNoErrAccess(t, err)
				requireContainsAllSet(t, got, resourceOps)
				requireContainsAllSet(t, got, accessright.AdminWildcard.ResolveAccessRights(resourceOps))
			})
		})

		t.Run("Graph16", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{ua2})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.New("read", "write"))
		})

		t.Run("Graph18To22", func(t *testing.T) {
			t.Run("Graph18", func(t *testing.T) {
				pap := newPAP(t)
				requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
				pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
				ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
				u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
				oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
				oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
				o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa2})
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
				got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
				requireNoErrAccess(t, err)
				requireEqualAccessRightSets(t, accessright.New(), got)
			})
			t.Run("Graph19", func(t *testing.T) {
				pap := newPAP(t)
				requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
				pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
				ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
				ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
				u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua2})
				oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
				o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
				got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
				requireNoErrAccess(t, err)
				requireEqualAccessRightSets(t, accessright.New(), got)
			})
			t.Run("Graph20", func(t *testing.T) {
				pap := newPAP(t)
				requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
				pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
				pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
				ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
				ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
				u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
				oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
				oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
				o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read", "write")))
				got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
				requireNoErrAccess(t, err)
				if !got.Contains("read") {
					t.Fatalf("expected read in %v", got)
				}
			})
			t.Run("Graph21", func(t *testing.T) {
				pap := newPAP(t)
				requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
				pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
				pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
				ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
				ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
				u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
				oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
				oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
				o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("write")))
				got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
				requireNoErrAccess(t, err)
				requireEqualAccessRightSets(t, accessright.New(), got)
			})
			t.Run("Graph22", func(t *testing.T) {
				pap := newPAP(t)
				requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
				pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
				_, _ = pap.Modify().Graph().CreatePolicyClass("pc2")
				ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
				u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
				oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
				o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
				requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
				got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
				requireNoErrAccess(t, err)
				requireContainsAllSet(t, got, accessright.New("read", "write"))
			})
		})
	})

	t.Run("PermissionsInOnlyOnePC", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write", "execute")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua3, _ := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{ua3})
		u1, _ := pap.Modify().Graph().CreateUserAttribute("u1", []int64{ua2})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Assign(oa3, []int64{oa1}))
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa3})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua3, oa1, accessright.New("read")))
		got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		requireEqualAccessRightSets(t, accessright.New(), got)
	})

	t.Run("ProhibitionsContainerTargets", func(t *testing.T) {
		t.Run("ContainerAsTarget", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("deny1", u1, accessright.New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, false))
			got, err := pap.Query().Access().ComputeDeniedPrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(oa1))
			requireNoErrAccess(t, err)
			if !got.Contains("read") {
				t.Fatalf("expected read denied in %v", got)
			}
		})
		t.Run("ContainerAsTargetComplement", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("deny1", u1, accessright.New("read"), map[int64]struct{}{}, map[int64]struct{}{oa1: {}}, false))
			got, err := pap.Query().Access().ComputeDeniedPrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(oa1))
			requireNoErrAccess(t, err)
			if got.Contains("read") {
				t.Fatalf("did not expect read denied in %v", got)
			}
		})
	})

	t.Run("GraphProhibitions", func(t *testing.T) {
		resourceOps := accessright.New("read", "write", "execute")

		t.Run("Graph23", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1})
			oa4, _ := pap.Modify().Graph().CreateObjectAttribute("oa4", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa3})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{oa4})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa3, accessright.New("read", "write", "execute")))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("deny", ua1, accessright.New("read"), map[int64]struct{}{oa1: {}, oa2: {}}, map[int64]struct{}{}, true))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("deny2", u1, accessright.New("write"), map[int64]struct{}{oa3: {}}, map[int64]struct{}{}, true))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New("execute"), got)
		})

		t.Run("Graph24", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
			o2, _ := pap.Modify().Graph().CreateObject("o2", []int64{oa2})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("deny", ua1, accessright.New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{oa2: {}}, true))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			if !got.Contains("read") {
				t.Fatalf("expected read in %v", got)
			}
			got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o2))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New(), got)
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read")))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateProcessProhibition("deny-process", u1, "1234", accessright.New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, false))
			got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByIDWithProcess(u1, "1234"), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New(), got)
		})

		t.Run("Graph25", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
			oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{oa1})
			oa4, _ := pap.Modify().Graph().CreateObjectAttribute("oa4", []int64{oa3})
			oa5, _ := pap.Modify().Graph().CreateObjectAttribute("oa5", []int64{oa2})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa4})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("deny", u1, accessright.New("read", "write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{oa4: {}}, true))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(oa5))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New(), got)
			got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.New("read", "write"))
		})

		t.Run("Graph25Conjunctive", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("deny", u1, accessright.New("read", "write"), map[int64]struct{}{oa1: {}, oa2: {}}, map[int64]struct{}{}, true))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			requireEqualAccessRightSets(t, accessright.New(), got)
		})

		t.Run("DeciderWithUA", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{ua2})
			_, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			_, _ = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("write")))
			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(ua1), policyctx.TargetNodeByID(oa1))
			requireNoErrAccess(t, err)
			requireContainsAllSet(t, got, accessright.New("read", "write"))
		})

		t.Run("ProhibitionsAllCombinations", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(resourceOps))
			pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
			oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1})
			oa4, _ := pap.Modify().Graph().CreateObjectAttribute("oa4", []int64{pc1})
			o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2, oa3})
			o2, _ := pap.Modify().Graph().CreateObject("o2", []int64{oa1, oa4})
			ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			u2, _ := pap.Modify().Graph().CreateUser("u2", []int64{ua1})
			u3, _ := pap.Modify().Graph().CreateUser("u3", []int64{ua1})
			u4, _ := pap.Modify().Graph().CreateUser("u4", []int64{ua1})
			requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("write"), map[int64]struct{}{oa1: {}, oa2: {}, oa3: {}}, map[int64]struct{}{}, true))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p2", u2, accessright.New("write"), map[int64]struct{}{oa1: {}, oa2: {}, oa3: {}}, map[int64]struct{}{}, false))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p3", u3, accessright.New("write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{oa2: {}}, true))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p4", u4, accessright.New("write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{oa2: {}}, false))
			requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p5", u4, accessright.New("write"), map[int64]struct{}{}, map[int64]struct{}{oa2: {}}, false))

			got, err := pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			if !got.Contains("read") || got.Contains("write") {
				t.Fatalf("expected read without write, got %v", got)
			}
			got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o2))
			requireNoErrAccess(t, err)
			if !got.Contains("read") || !got.Contains("write") {
				t.Fatalf("expected read and write, got %v", got)
			}
			got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u2), policyctx.TargetNodeByID(o2))
			requireNoErrAccess(t, err)
			if !got.Contains("read") || got.Contains("write") {
				t.Fatalf("expected read without write, got %v", got)
			}
			got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u3), policyctx.TargetNodeByID(o2))
			requireNoErrAccess(t, err)
			if !got.Contains("read") || got.Contains("write") {
				t.Fatalf("expected read without write, got %v", got)
			}
			got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u4), policyctx.TargetNodeByID(o1))
			requireNoErrAccess(t, err)
			if !got.Contains("read") || got.Contains("write") {
				t.Fatalf("expected read without write, got %v", got)
			}
			got, err = pap.Query().Access().ComputePrivileges(policyctx.UserNodeByID(u4), policyctx.TargetNodeByID(o2))
			requireNoErrAccess(t, err)
			if !got.Contains("read") || got.Contains("write") {
				t.Fatalf("expected read without write, got %v", got)
			}
		})
	})

	t.Run("Explain", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))

		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))

		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{oa2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read", "write")))

		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa3})

		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", u1, accessright.New("write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, true))
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p2", u1, accessright.New("write"), map[int64]struct{}{}, map[int64]struct{}{oa1: {}}, true))

		got, err := pap.Query().Access().Explain(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)

		want := explainmodel.NewExplain(
			accessright.New("read"),
			[]explainmodel.PolicyClassExplain{
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc1"),
					accessright.New("read", "write"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("read", "write"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
					},
				),
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc2"),
					accessright.New("read", "write"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa3"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa2"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua2"), accessright.New("read", "write"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc2"), nil),
						},
					},
				),
			},
			accessright.New("write"),
			[]commonprohibition.Prohibition{
				newExpectedNodeProhibition("p1", u1, accessright.New("write"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, true),
			},
		)
		requireExplainEqual(t, want, got)
	})

	t.Run("Explain2", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))

		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{ua1})
		ua3, _ := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{ua1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
		oa3, _ := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{oa1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua3, oa3, accessright.New("read")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))

		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua4, _ := pap.Modify().Graph().CreateUserAttribute("ua4", []int64{pc2})
		oa4, _ := pap.Modify().Graph().CreateObjectAttribute("oa4", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua4, oa4, accessright.New("read")))

		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua2, ua3, ua4})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa2, oa3, oa4})

		got, err := pap.Query().Access().Explain(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		want := explainmodel.NewExplain(
			accessright.New("read"),
			[]explainmodel.PolicyClassExplain{
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc2"),
					accessright.New("read"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa4"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua4"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua4")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc2"), nil),
						},
					},
				),
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc1"),
					accessright.New("read"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa3"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua3"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua3")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2"), mustNodeValueByName(t, pap, "ua1")),
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua3"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa2"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua2"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2"), mustNodeValueByName(t, pap, "ua1")),
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua3"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
					},
				),
			},
			accessright.New(),
			nil,
		)
		requireExplainEqual(t, want, got)

		requireNoErrAccess(t, pap.Modify().Graph().Deassign(o1, []int64{oa4}))
		got, err = pap.Query().Access().Explain(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		want = explainmodel.NewExplain(
			accessright.New("read"),
			[]explainmodel.PolicyClassExplain{
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc1"),
					accessright.New("read"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa3"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua3"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua3")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2"), mustNodeValueByName(t, pap, "ua1")),
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua3"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa2"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua2"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2"), mustNodeValueByName(t, pap, "ua1")),
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua3"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
					},
				),
			},
			accessright.New(),
			nil,
		)
		requireExplainEqual(t, want, got)
	})

	t.Run("ExplainOnObjAttrWithAssociation", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa2, accessright.New("read")))
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})

		got, err := pap.Query().Access().Explain(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(oa2))
		requireNoErrAccess(t, err)
		want := explainmodel.NewExplain(
			accessright.New("read", "write"),
			[]explainmodel.PolicyClassExplain{
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc1"),
					accessright.New("read", "write"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa2"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("write"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
					},
				),
			},
			accessright.New(),
			nil,
		)
		requireExplainEqual(t, want, got)
	})

	t.Run("ExplainNoPaths", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		_, _ = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("write")))
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})

		got, err := pap.Query().Access().Explain(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		want := explainmodel.NewExplain(
			accessright.New(),
			[]explainmodel.PolicyClassExplain{
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc1"),
					accessright.New(),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("write"), nil),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
					},
				),
			},
			accessright.New(),
			nil,
		)
		requireExplainEqual(t, want, got)
	})

	t.Run("ExplainPathsButNoPrivileges", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("write")))

		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))

		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})

		got, err := pap.Query().Access().Explain(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		want := explainmodel.NewExplain(
			accessright.New(),
			[]explainmodel.PolicyClassExplain{
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc1"),
					accessright.New("write"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("write"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
					},
				),
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc2"),
					accessright.New("read"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa2"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua2"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc2"), nil),
						},
					},
				),
			},
			accessright.New(),
			nil,
		)
		requireExplainEqual(t, want, got)
	})

	t.Run("ExplainMultiplePolicyClasses", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))

		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read", "write")))
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})

		got, err := pap.Query().Access().Explain(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		want := explainmodel.NewExplain(
			accessright.New("read", "write"),
			[]explainmodel.PolicyClassExplain{
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc1"),
					accessright.New("read", "write"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("read", "write"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
					},
				),
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc2"),
					accessright.New("read", "write"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa2"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua2"), accessright.New("read", "write"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc2"), nil),
						},
					},
				),
			},
			accessright.New(),
			nil,
		)
		requireExplainEqual(t, want, got)

		requireNoErrAccess(t, pap.Reset())
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ = pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ = pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		pc2, _ = pap.Modify().Graph().CreatePolicyClass("pc2")
		ua2, _ = pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa2, _ = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))
		u1, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		o1, _ = pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})

		got, err = pap.Query().Access().Explain(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1))
		requireNoErrAccess(t, err)
		want = explainmodel.NewExplain(
			accessright.New("read"),
			[]explainmodel.PolicyClassExplain{
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc1"),
					accessright.New("read", "write"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa1"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua1"), accessright.New("read", "write"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua1")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc1"), nil),
						},
					},
				),
				explainmodel.NewPolicyClassExplain(
					mustNodeValueByName(t, pap, "pc2"),
					accessright.New("read"),
					[][]explainmodel.ExplainNode{
						{
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "o1"), nil),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "oa2"), []explainmodel.ExplainAssociation{
								explainmodel.NewExplainAssociation(mustNodeValueByName(t, pap, "ua2"), accessright.New("read"), []explainmodel.Path{
									explainmodel.NewPath(mustNodeValueByName(t, pap, "u1"), mustNodeValueByName(t, pap, "ua2")),
								}),
							}),
							explainmodel.NewExplainNode(mustNodeValueByName(t, pap, "pc2"), nil),
						},
					},
				),
			},
			accessright.New(),
			nil,
		)
		requireExplainEqual(t, want, got)
	})

	t.Run("ComputeRequiredAttributeSets", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		pc2, _ := pap.Modify().Graph().CreatePolicyClass("pc2")
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc2})
		oa2, _ := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc2})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa2, accessright.New("read")))
		_, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1, ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1, oa2})

		req, err := pap.Query().Access().ComputeRequiredAttributeSets(policyctx.TargetNodeByID(o1), accessright.New("read"))
		requireNoErrAccess(t, err)
		requireIDSetContains(t, req[pc1], ua1)
		requireIDSetContains(t, req[pc2], ua2)

		_, _ = pap.Modify().Graph().CreateUser("u2", []int64{ua2})
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", ua1, accessright.New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, false))
		req, err = pap.Query().Access().ComputeRequiredAttributeSets(policyctx.TargetNodeByID(o1), accessright.New("read"))
		requireNoErrAccess(t, err)
		if _, ok := req[pc1][ua1]; ok {
			t.Fatalf("did not expect ua1 in required set after prohibition: %v", req[pc1])
		}
		requireIDSetContains(t, req[pc2], ua2)
	})

	t.Run("ComputeRequiredAttributeSets_prohibitionFiltersUA", func(t *testing.T) {
		pap := newPAP(t)
		requireNoErrAccess(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		oa1, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
		requireNoErrAccess(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("read", "write")))
		_, _ = pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		_, _ = pap.Modify().Graph().CreateUser("u2", []int64{ua2})
		o1, _ := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
		requireNoErrAccess(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", ua1, accessright.New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, false))
		req, err := pap.Query().Access().ComputeRequiredAttributeSets(policyctx.TargetNodeByID(o1), accessright.New("read"))
		requireNoErrAccess(t, err)
		if _, ok := req[pc1][ua1]; ok {
			t.Fatalf("did not expect ua1 in required set after prohibition: %v", req[pc1])
		}
		requireIDSetContains(t, req[pc1], ua2)
	})
}

func requireNoErrAccess(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireEqualAccessRightSets(t *testing.T, expected, actual accessright.AccessRightSet) {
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

func requireNodePrivilegeMap(t *testing.T, got map[*commonnode.Node]accessright.AccessRightSet, want map[string]accessright.AccessRightSet) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len(node privilege map) = %d, want %d", len(got), len(want))
	}
	byName := map[string]accessright.AccessRightSet{}
	for n, arset := range got {
		byName[n.GetName()] = arset
	}
	for name, wantSet := range want {
		gotSet, ok := byName[name]
		if !ok {
			t.Fatalf("missing node %q in %v", name, byName)
		}
		requireEqualAccessRightSets(t, wantSet, gotSet)
	}
}

func requireIDPrivilegeMap(t *testing.T, got map[int64]accessright.AccessRightSet, want map[int64]accessright.AccessRightSet) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len(id privilege map) = %d, want %d", len(got), len(want))
	}
	for id, wantSet := range want {
		gotSet, ok := got[id]
		if !ok {
			t.Fatalf("missing id %d in %v", id, got)
		}
		requireEqualAccessRightSets(t, wantSet, gotSet)
	}
}

func requireSubgraphPrivileges(t *testing.T, got subgraph.SubgraphPrivileges, wantName string, wantPrivs accessright.AccessRightSet, wantAsc []subgraph.SubgraphPrivileges) {
	t.Helper()
	if got.Node().GetName() != wantName {
		t.Fatalf("subgraph node = %q, want %q", got.Node().GetName(), wantName)
	}
	requireEqualAccessRightSets(t, wantPrivs, got.Privileges())
	if len(got.Ascendants()) != len(wantAsc) {
		t.Fatalf("ascendants len = %d, want %d", len(got.Ascendants()), len(wantAsc))
	}
	for _, wantChild := range wantAsc {
		found := false
		for _, gotChild := range got.Ascendants() {
			if gotChild.Node().GetName() == wantChild.Node().GetName() {
				requireSubgraphPrivileges(t, gotChild, wantChild.Node().GetName(), wantChild.Privileges(), wantChild.Ascendants())
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing subgraph child %q", wantChild.Node().GetName())
		}
	}
}

func requireIDSetContains(t *testing.T, set map[int64]struct{}, id int64) {
	t.Helper()
	if _, ok := set[id]; !ok {
		t.Fatalf("expected %d in %v", id, set)
	}
}

func requireContainsAllSet(t *testing.T, got, want accessright.AccessRightSet) {
	t.Helper()
	for ar := range want {
		if !got.Contains(ar) {
			t.Fatalf("expected access right %q in %v", ar, got)
		}
	}
}

func requireNotContainsAllSet(t *testing.T, got, want accessright.AccessRightSet) {
	t.Helper()
	for ar := range want {
		if got.Contains(ar) {
			t.Fatalf("did not expect access right %q in %v", ar, got)
		}
	}
}

func requireExplainEqual(t *testing.T, want, got explainmodel.Explain) {
	t.Helper()
	requireEqualAccessRightSets(t, want.Privileges(), got.Privileges())
	requireEqualAccessRightSets(t, want.DeniedPrivileges(), got.DeniedPrivileges())

	wantProhibitions := normalizeProhibitions(want.Prohibitions())
	gotProhibitions := normalizeProhibitions(got.Prohibitions())
	if strings.Join(wantProhibitions, "\n") != strings.Join(gotProhibitions, "\n") {
		t.Fatalf("prohibitions mismatch\nwant:\n%s\n\ngot:\n%s", strings.Join(wantProhibitions, "\n"), strings.Join(gotProhibitions, "\n"))
	}

	wantPCs := normalizePolicyClassExplains(want.PolicyClasses())
	gotPCs := normalizePolicyClassExplains(got.PolicyClasses())
	if strings.Join(wantPCs, "\n") != strings.Join(gotPCs, "\n") {
		t.Fatalf("policy class explain mismatch\nwant:\n%s\n\ngot:\n%s", strings.Join(wantPCs, "\n"), strings.Join(gotPCs, "\n"))
	}
}

func mustNodeValueByName(t *testing.T, pap *corepap.PAP, name string) commonnode.Node {
	t.Helper()
	n, err := pap.Query().Graph().GetNodeByName(name)
	if err != nil {
		t.Fatalf("GetNodeByName(%q) error = %v", name, err)
	}
	return *commonnode.NewNodeFromNode(n)
}

func newExpectedNodeProhibition(name string, nodeID int64, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, conjunctive bool) commonprohibition.Prohibition {
	p := commonprohibition.NewProhibition(name, arset, inclusionSet, exclusionSet, conjunctive)
	p.NodeID = &nodeID
	return *p
}

func normalizePolicyClassExplains(in []explainmodel.PolicyClassExplain) []string {
	out := make([]string, 0, len(in))
	for _, pc := range in {
		pathStrings := make([]string, 0, len(pc.Paths()))
		for _, path := range pc.Paths() {
			nodeStrings := make([]string, 0, len(path))
			for _, explainNode := range path {
				assocStrings := make([]string, 0, len(explainNode.Associations()))
				for _, assoc := range explainNode.Associations() {
					userPathStrings := make([]string, 0, len(assoc.UserPaths()))
					for _, userPath := range assoc.UserPaths() {
						userPathStrings = append(userPathStrings, normalizePath(userPath))
					}
					sort.Strings(userPathStrings)
					assocStrings = append(assocStrings, normalizeNode(assoc.UA())+"|"+normalizeAccessRightSet(assoc.ARSet())+"|"+strings.Join(userPathStrings, ","))
				}
				sort.Strings(assocStrings)
				nodeStrings = append(nodeStrings, normalizeNode(explainNode.Node())+"{"+strings.Join(assocStrings, ";")+"}")
			}
			pathStrings = append(pathStrings, strings.Join(nodeStrings, " -> "))
		}
		sort.Strings(pathStrings)
		out = append(out, normalizeNode(pc.PC())+"|"+normalizeAccessRightSet(pc.ARSet())+"|"+strings.Join(pathStrings, " || "))
	}
	sort.Strings(out)
	return out
}

func normalizePath(path explainmodel.Path) string {
	names := make([]string, 0, len(path.Nodes()))
	for _, n := range path.Nodes() {
		names = append(names, normalizeNode(n))
	}
	return strings.Join(names, " -> ")
}

func normalizeProhibitions(in []commonprohibition.Prohibition) []string {
	out := make([]string, 0, len(in))
	for _, p := range in {
		subject := ""
		if p.UserID != nil {
			subject = "user:" + strconv.FormatInt(*p.UserID, 10)
		} else if p.NodeID != nil {
			subject = "node:" + strconv.FormatInt(*p.NodeID, 10)
		}
		out = append(out, p.Name+"|"+subject+"|"+normalizeAccessRightSet(p.AccessRightSet)+"|"+normalizeIDSet(p.InclusionSet)+"|"+normalizeIDSet(p.ExclusionSet)+"|"+strconv.FormatBool(p.IsConjunctive))
	}
	sort.Strings(out)
	return out
}

func normalizeNode(n commonnode.Node) string {
	return n.GetType().String() + ":" + n.GetName()
}

func normalizeAccessRightSet(set accessright.AccessRightSet) string {
	values := make([]string, 0, len(set))
	for value := range set {
		values = append(values, value)
	}
	sort.Strings(values)
	return strings.Join(values, ",")
}

func normalizeIDSet(set map[int64]struct{}) string {
	values := make([]string, 0, len(set))
	for id := range set {
		values = append(values, strconv.FormatInt(id, 10))
	}
	sort.Strings(values)
	return strings.Join(values, ",")
}

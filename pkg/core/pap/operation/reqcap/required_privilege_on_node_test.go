package reqcap_test

import (
	"reflect"
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestRequiredPrivilegeOnNode(t *testing.T) {
	t.Run("isSatisfiedWhenUserHasRequiredPrivileges", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		setupAdminAssociationFixture(t, pap, accessright.NewAdmin(accessright.AdminGraphNodeCreate))

		req := reqcap.NewRequiredPrivilegeOnNode(
			admin.PMAdminBaseOA.NodeName(),
			accessright.NewAdmin(accessright.AdminGraphNodeCreate),
		)

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(util.ID("u1")), arg.NewArgs())
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if !ok {
			t.Fatal("expected required privilege on node to be satisfied")
		}
	})

	t.Run("isSatisfiedReturnsFalseWhenUserLacksPrivileges", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		readFixture := setupReadAssociationFixture(t, pap, false)

		req := reqcap.NewRequiredPrivilegeOnNode(
			admin.PMAdminBaseOA.NodeName(),
			accessright.NewAdmin(accessright.AdminGraphNodeCreate),
		)

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(readFixture.userID), arg.NewArgs())
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if ok {
			t.Fatal("expected required privilege on node to fail")
		}
	})

	t.Run("constructorStoresNameAndRequiredAccessRights", func(t *testing.T) {
		req := reqcap.NewRequiredPrivilegeOnNode(
			admin.PMAdminBaseOA.NodeName(),
			accessright.NewAdmin(accessright.AdminGraphNodeCreate),
		)

		if req.GetName() != admin.PMAdminBaseOA.NodeName() {
			t.Fatalf("expected name %q, got %q", admin.PMAdminBaseOA.NodeName(), req.GetName())
		}
		if !req.GetRequired().Contains(accessright.AdminGraphNodeCreate.String()) {
			t.Fatalf("expected required set to contain %q", accessright.AdminGraphNodeCreate.String())
		}
	})

	t.Run("deepEqualityByValue", func(t *testing.T) {
		a := reqcap.NewRequiredPrivilegeOnNode("node1", accessright.New("read"))
		b := reqcap.NewRequiredPrivilegeOnNode("node1", accessright.New("read"))
		c := reqcap.NewRequiredPrivilegeOnNode("node2", accessright.New("read"))
		d := reqcap.NewRequiredPrivilegeOnNode("node1", accessright.New("write"))

		requireDeepEqual(t, a, b)
		if reflect.DeepEqual(a, c) {
			t.Fatal("expected node name difference to make values unequal")
		}
		if reflect.DeepEqual(a, d) {
			t.Fatal("expected required access right difference to make values unequal")
		}
	})
}

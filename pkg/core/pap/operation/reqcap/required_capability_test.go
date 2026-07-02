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

func TestRequiredCapability(t *testing.T) {
	t.Run("isSatisfiedWithEmptyPrivileges", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		req := reqcap.NewRequiredCapability()

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(util.ID("u1")), arg.NewArgs())
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if !ok {
			t.Fatal("expected empty required capability to be satisfied")
		}
	})

	t.Run("isSatisfiedWhenAllPrivilegesMet", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		setupAdminAssociationFixture(t, pap, accessright.NewAdmin(
			accessright.AdminGraphNodeCreate,
			accessright.AdminGraphNodeDelete,
		))

		req := reqcap.NewRequiredCapability(
			reqcap.NewRequiredPrivilegeOnNode(
				admin.PMAdminBaseOA.NodeName(),
				accessright.NewAdmin(accessright.AdminGraphNodeCreate),
			),
			reqcap.NewRequiredPrivilegeOnNode(
				admin.PMAdminBaseOA.NodeName(),
				accessright.NewAdmin(accessright.AdminGraphNodeDelete),
			),
		)

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(util.ID("u1")), arg.NewArgs())
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if !ok {
			t.Fatal("expected required capability to be satisfied")
		}
	})

	t.Run("isSatisfiedReturnsFalseWhenOnePrivilegeFails", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		setupAdminAssociationFixture(t, pap, accessright.NewAdmin(accessright.AdminGraphNodeCreate))

		req := reqcap.NewRequiredCapability(
			reqcap.NewRequiredPrivilegeOnNode(
				admin.PMAdminBaseOA.NodeName(),
				accessright.NewAdmin(accessright.AdminGraphNodeCreate),
			),
			reqcap.NewRequiredPrivilegeOnNode(
				admin.PMAdminBaseOA.NodeName(),
				accessright.NewAdmin(accessright.AdminGraphNodeDelete),
			),
		)

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(util.ID("u1")), arg.NewArgs())
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if ok {
			t.Fatal("expected required capability to fail when one privilege is missing")
		}
	})
}

func newReqCapTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func setupAdminAssociationFixture(t *testing.T, pap *util.TestPAP, rights accessright.AccessRightSet) {
	t.Helper()
	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}
	pcID, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass() error = %v", err)
	}
	uaID, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pcID})
	if err != nil {
		t.Fatalf("CreateUserAttribute() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pcID}); err != nil {
		t.Fatalf("CreateObjectAttribute() error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(uaID, admin.PMAdminBaseOA.NodeID(), rights); err != nil {
		t.Fatalf("Associate() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{uaID}); err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
}

func requireDeepEqual(t *testing.T, expected, actual any) {
	t.Helper()
	if !reflect.DeepEqual(expected, actual) {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

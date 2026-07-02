package reqcap_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestRequiredPrivilegeOnParameter(t *testing.T) {
	t.Run("isSatisfiedWithNodeIDParam", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		fixture := setupReadAssociationFixture(t, pap, false)

		formal := param.NewNodeIDFormalParameter("target")
		req := reqcap.NewRequiredPrivilegeOnParameter(formal.FormalParameter, accessright.New("read"))

		args := arg.NewArgs()
		args, err := args.Put(formal.FormalParameter, fixture.oa1ID)
		if err != nil {
			t.Fatalf("Put() error = %v", err)
		}

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(fixture.userID), args)
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if !ok {
			t.Fatal("expected node ID parameter privilege check to pass")
		}
	})

	t.Run("isSatisfiedWithNodeNameParam", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		fixture := setupReadAssociationFixture(t, pap, false)

		formal := param.NewNodeNameFormalParameter("target")
		req := reqcap.NewRequiredPrivilegeOnParameter(formal.FormalParameter, accessright.New("read"))

		args := arg.NewArgs()
		args, err := args.Put(formal.FormalParameter, "oa1")
		if err != nil {
			t.Fatalf("Put() error = %v", err)
		}

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(fixture.userID), args)
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if !ok {
			t.Fatal("expected node name parameter privilege check to pass")
		}
	})

	t.Run("isSatisfiedWithNodeIDListParam", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		fixture := setupReadAssociationFixture(t, pap, true)

		formal := param.NewNodeIDListFormalParameter("targets")
		req := reqcap.NewRequiredPrivilegeOnParameter(formal.FormalParameter, accessright.New("read"))

		args := arg.NewArgs()
		args, err := args.Put(formal.FormalParameter, []int64{fixture.oa1ID, fixture.oa2ID})
		if err != nil {
			t.Fatalf("Put() error = %v", err)
		}

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(fixture.userID), args)
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if !ok {
			t.Fatal("expected node ID list parameter privilege check to pass")
		}
	})

	t.Run("isSatisfiedWithNodeNameListParam", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		fixture := setupReadAssociationFixture(t, pap, true)

		formal := param.NewNodeNameListFormalParameter("targets")
		req := reqcap.NewRequiredPrivilegeOnParameter(formal.FormalParameter, accessright.New("read"))

		args := arg.NewArgs()
		args, err := args.Put(formal.FormalParameter, []string{"oa1", "oa2"})
		if err != nil {
			t.Fatalf("Put() error = %v", err)
		}

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(fixture.userID), args)
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if !ok {
			t.Fatal("expected node name list parameter privilege check to pass")
		}
	})

	t.Run("isSatisfiedReturnsFalseWhenOneNodeFails", func(t *testing.T) {
		pap := newReqCapTestPAP(t)
		fixture := setupReadAssociationFixture(t, pap, false)

		formal := param.NewNodeNameListFormalParameter("targets")
		req := reqcap.NewRequiredPrivilegeOnParameter(formal.FormalParameter, accessright.New("read"))

		args := arg.NewArgs()
		args, err := args.Put(formal.FormalParameter, []string{"oa1", "oa2"})
		if err != nil {
			t.Fatalf("Put() error = %v", err)
		}

		ok, err := req.IsSatisfied(pap, policyctx.UserNodeByID(fixture.userID), args)
		if err != nil {
			t.Fatalf("IsSatisfied() error = %v", err)
		}
		if ok {
			t.Fatal("expected privilege check to fail when one node lacks access")
		}
	})
}

type readAssociationFixture struct {
	userID int64
	oa1ID  int64
	oa2ID  int64
}

func setupReadAssociationFixture(t *testing.T, pap *util.TestPAP, withOA2Access bool) readAssociationFixture {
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
	oa1ID, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pcID})
	if err != nil {
		t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
	}
	oa2ID, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pcID})
	if err != nil {
		t.Fatalf("CreateObjectAttribute(oa2) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(uaID, oa1ID, accessright.New("read")); err != nil {
		t.Fatalf("Associate(oa1) error = %v", err)
	}
	if withOA2Access {
		if err := pap.Modify().Graph().Associate(uaID, oa2ID, accessright.New("read")); err != nil {
			t.Fatalf("Associate(oa2) error = %v", err)
		}
	}
	userID, err := pap.Modify().Graph().CreateUser("u1", []int64{uaID})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	return readAssociationFixture{userID: userID, oa1ID: oa1ID, oa2ID: oa2ID}
}

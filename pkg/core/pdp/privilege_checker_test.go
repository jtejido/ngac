package pdp_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
)

func TestPrivilegeChecker(t *testing.T) {
	pap := newPDPTestPAP(t)

	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}

	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass() error = %v", err)
	}
	ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute() error = %v", err)
	}
	oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute() error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")); err != nil {
		t.Fatalf("Associate(ua1, oa1) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New(accessright.AdminGraphAssignmentDescendantCreate.String())); err != nil {
		t.Fatalf("Associate(ua1, PMAdminBaseOA) error = %v", err)
	}

	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	if err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}
	o1, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
	if err != nil {
		t.Fatalf("CreateObject() error = %v", err)
	}

	if err := pap.Check(context.UserNodeByID(u1), context.TargetNodeByID(o1), []string{"read"}); err != nil {
		t.Fatalf("Check(read) error = %v", err)
	}
	if err := pap.Check(context.UserNodeByID(u1), context.TargetNodeByID(pc1), []string{accessright.AdminGraphAssignmentDescendantCreate.String()}); err != nil {
		t.Fatalf("Check(admin descendant create) error = %v", err)
	}
	if err := pap.Check(context.UserNodeByID(u1), context.TargetNodeByID(pc1), []string{accessright.AdminGraphNodeCreate.String()}); err == nil {
		t.Fatal("expected unauthorized admin node create check error")
	} else if _, ok := err.(*pdp.UnauthorizedException); !ok {
		t.Fatalf("Check(admin node create) error = %T, want *pdp.UnauthorizedException", err)
	}
}

package operation_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestEmptyToCheck(t *testing.T) {
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}

	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}
	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass() error = %v", err)
	}
	ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute() error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")); err != nil {
		t.Fatalf("Associate() error = %v", err)
	}
	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	if err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	u2, err := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
	if err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}
	o1, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
	if err != nil {
		t.Fatalf("CreateObject() error = %v", err)
	}

	if err := pap.Check(policyctx.UserNodeByID(u1), policyctx.TargetNodeByID(o1), []string{}); err != nil {
		t.Fatalf("Check() error = %v", err)
	}

	if err := pap.Check(policyctx.UserNodeByID(u2), policyctx.TargetNodeByID(o1), []string{}); err == nil {
		t.Fatal("expected unauthorized error")
	}
}

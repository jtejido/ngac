package adjudicator_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestPrivilegeChecker(t *testing.T) {
	papInstance := newAdjudicatorTestPAP(t)

	if _, err := pml.Execute(
		papInstance.PAP,
		policyctx.UserNodeByName("u1"),
		`
set resource access rights ["read", "write"]

create PC "pc1"
	create ua "ua1" in ["pc1"]
	create ua "ua2" in ["pc1"]

	create oa "oa1" in ["pc1"]
	create oa "oa2" in ["pc1"]

	associate "ua1" to "oa1" with ["read", "write"]
	associate "ua1" to PM_ADMIN_BASE_OA with ["read"]

create U "u1" in ["ua1"]
create U "u2" in ["ua2"]

create O "o1" in ["oa1"]
`,
	); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	t.Run("testCheckUserAndTargetDoesNotExist", func(t *testing.T) {
		if err := papInstance.CheckByTargetID(policyctx.UserNodeByID(-99), util.ID("o1"), []string{"read"}); err == nil {
			t.Fatal("CheckByTargetID(missing user) error = nil, want NodeDoesNotExistException")
		} else if _, ok := err.(*exception.NodeDoesNotExistException); !ok {
			t.Fatalf("CheckByTargetID(missing user) error = %T, want *NodeDoesNotExistException", err)
		}

		if err := papInstance.CheckByTargetID(policyctx.UserNodeByName("u1"), util.ID("o2"), []string{"read"}); err == nil {
			t.Fatal("CheckByTargetID(missing target) error = nil, want NodeDoesNotExistException")
		} else if _, ok := err.(*exception.NodeDoesNotExistException); !ok {
			t.Fatalf("CheckByTargetID(missing target) error = %T, want *NodeDoesNotExistException", err)
		}
	})

	t.Run("testCheckNodeIsPC", func(t *testing.T) {
		if err := papInstance.CheckByTargetID(policyctx.UserNodeByName("u1"), util.ID("pc1"), []string{"read"}); err != nil {
			t.Fatalf("CheckByTargetID(pc1) error = %v", err)
		}
	})

	t.Run("testAuthorize", func(t *testing.T) {
		if err := papInstance.CheckByTargetID(policyctx.UserNodeByName("u1"), util.ID("o1"), []string{"read"}); err != nil {
			t.Fatalf("CheckByTargetID(o1) error = %v", err)
		}
	})

	t.Run("testUnauthorized", func(t *testing.T) {
		if err := papInstance.CheckByTargetID(policyctx.UserNodeByID(util.ID("u2")), util.ID("o1"), []string{"read"}); err == nil {
			t.Fatal("CheckByTargetID(u2, o1, read) error = nil, want unauthorized")
		}
	})

	t.Run("testEmptyAccessRights", func(t *testing.T) {
		if err := papInstance.CheckByTargetID(policyctx.UserNodeByName("u1"), util.ID("o1"), []string{}); err != nil {
			t.Fatalf("CheckByTargetID(o1, empty) error = %v", err)
		}
	})
}

func newAdjudicatorTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()

	papInstance, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return papInstance
}

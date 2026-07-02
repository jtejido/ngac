package modification_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestProhibitionsModificationAdjudicator(t *testing.T) {
	t.Run("createNodeAndProcessProhibition", func(t *testing.T) {
		pap, u1, u2, oa1 := newProhibitionsModificationTestPAP(t)
		okTx := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		failTx := pdp.NewPDPTx(context.UserNodeByID(u2), pap)

		err := okTx.Modify().Prohibitions().CreateNodeProhibition(
			"pro1",
			u2,
			accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String()),
			map[int64]struct{}{oa1: {}},
			map[int64]struct{}{},
			true,
		)
		if err != nil {
			t.Fatalf("CreateNodeProhibition() error = %v", err)
		}
		if !hasNodeProhibition(t, pap, u2) {
			t.Fatal("expected node prohibition for u2")
		}

		err = okTx.Modify().Prohibitions().CreateProcessProhibition(
			"pro2",
			u2,
			"123",
			accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String()),
			map[int64]struct{}{oa1: {}},
			map[int64]struct{}{},
			true,
		)
		if err != nil {
			t.Fatalf("CreateProcessProhibition() error = %v", err)
		}
		if !hasProcessProhibition(t, pap, "123") {
			t.Fatal("expected process prohibition for process 123")
		}

		err = failTx.Modify().Prohibitions().CreateNodeProhibition(
			"pro3",
			u2,
			accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String()),
			map[int64]struct{}{oa1: {}},
			map[int64]struct{}{},
			true,
		)
		if err == nil {
			t.Fatal("expected unauthorized CreateNodeProhibition error")
		}

		err = failTx.Modify().Prohibitions().CreateProcessProhibition(
			"pro4",
			u2,
			"123",
			accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String()),
			map[int64]struct{}{oa1: {}},
			map[int64]struct{}{},
			true,
		)
		if err == nil {
			t.Fatal("expected unauthorized CreateProcessProhibition error")
		}
	})

	t.Run("deleteProhibition", func(t *testing.T) {
		pap, u1, u2, oa1 := newProhibitionsModificationTestPAP(t)
		okTx := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		failTx := pdp.NewPDPTx(context.UserNodeByID(u2), pap)

		err := okTx.Modify().Prohibitions().CreateNodeProhibition(
			"pro1",
			u2,
			accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String()),
			map[int64]struct{}{oa1: {}},
			map[int64]struct{}{},
			true,
		)
		if err != nil {
			t.Fatalf("CreateNodeProhibition(pro1) error = %v", err)
		}

		if err := failTx.Modify().Prohibitions().DeleteProhibition("pro1"); err == nil {
			t.Fatal("expected unauthorized DeleteProhibition error")
		}
		if err := okTx.Modify().Prohibitions().DeleteProhibition("pro1"); err != nil {
			t.Fatalf("DeleteProhibition(pro1) error = %v", err)
		}
		if hasNodeProhibition(t, pap, u2) {
			t.Fatal("expected node prohibition for u2 to be deleted")
		}
	})
}

func newProhibitionsModificationTestPAP(t *testing.T) (*util.TestPAP, int64, int64, int64) {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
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
		t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
	}
	oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute(oa2) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New(accessright.AdminWildcard.String())); err != nil {
		t.Fatalf("Associate(ua1, oa1) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, oa2, accessright.New(accessright.AdminWildcard.String())); err != nil {
		t.Fatalf("Associate(ua1, oa2) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New(accessright.AdminWildcard.String())); err != nil {
		t.Fatalf("Associate(ua1, PMAdminBaseOA) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, ua2, accessright.New(accessright.AdminWildcard.String())); err != nil {
		t.Fatalf("Associate(ua1, ua2) error = %v", err)
	}
	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	if err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	u2, err := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
	if err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1}); err != nil {
		t.Fatalf("CreateObject(o1) error = %v", err)
	}

	return pap, u1, u2, oa1
}

func hasNodeProhibition(t *testing.T, pap *util.TestPAP, nodeID int64) bool {
	t.Helper()
	prohibitions, err := pap.Query().Prohibitions().GetProhibitions()
	if err != nil {
		t.Fatalf("GetProhibitions() error = %v", err)
	}
	for _, prohibition := range prohibitions {
		if subject, ok := prohibition.SubjectNodeID(); ok && subject == nodeID {
			return true
		}
	}
	return false
}

func hasProcessProhibition(t *testing.T, pap *util.TestPAP, process string) bool {
	t.Helper()
	prohibitions, err := pap.Query().Prohibitions().GetProhibitions()
	if err != nil {
		t.Fatalf("GetProhibitions() error = %v", err)
	}
	for _, prohibition := range prohibitions {
		if prohibition.Process == process {
			return true
		}
	}
	return false
}

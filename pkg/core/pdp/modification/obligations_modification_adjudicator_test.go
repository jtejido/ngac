package modification_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestObligationsModificationAdjudicator(t *testing.T) {
	t.Run("createObligation", func(t *testing.T) {
		pap, u1, _ := newObligationsModificationTestPAP(t)
		okTx := pdp.NewPDPTx(context.UserNodeByID(u1), pap)

		err := okTx.Modify().Obligations().CreateObligation(
			context.UserNodeByID(u1),
			"name",
			event.NewEventPattern(struct{}{}, struct{}{}),
			response.NewObligationResponse("e", nil),
		)
		if err != nil {
			t.Fatalf("CreateObligation() error = %v", err)
		}
		if exists, err := pap.Query().Obligations().ObligationExists("name"); err != nil {
			t.Fatalf("ObligationExists(name) error = %v", err)
		} else if !exists {
			t.Fatal("expected obligation name to exist")
		}
	})

	t.Run("deleteObligation", func(t *testing.T) {
		pap, u1, u2 := newObligationsModificationTestPAP(t)
		okTx := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		failTx := pdp.NewPDPTx(context.UserNodeByID(u2), pap)

		for _, name := range []string{"test", "test2"} {
			err := okTx.Modify().Obligations().CreateObligation(
				context.UserNodeByID(u1),
				name,
				event.NewEventPattern(struct{}{}, struct{}{}),
				response.NewObligationResponse("e", nil),
			)
			if err != nil {
				t.Fatalf("CreateObligation(%q) error = %v", name, err)
			}
		}

		if err := okTx.Modify().Obligations().DeleteObligation("test"); err != nil {
			t.Fatalf("DeleteObligation(test) error = %v", err)
		}
		if exists, err := pap.Query().Obligations().ObligationExists("test"); err != nil {
			t.Fatalf("ObligationExists(test) error = %v", err)
		} else if exists {
			t.Fatal("expected test obligation to be deleted")
		}
		if err := failTx.Modify().Obligations().DeleteObligation("test2"); err == nil {
			t.Fatal("expected unauthorized DeleteObligation(test2) error")
		}
	})
}

func newObligationsModificationTestPAP(t *testing.T) (*util.TestPAP, int64, int64) {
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

	return pap, u1, u2
}

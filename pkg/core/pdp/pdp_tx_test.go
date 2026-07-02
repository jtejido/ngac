package pdp_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/serialization/json"
	"github.com/jtejido/ngac/pkg/core/pdp"
)

func TestPDPTx(t *testing.T) {
	t.Run("reset", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		u2, _ := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New(accessright.AdminWildcard.String())); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}

		tx2 := pdp.NewPDPTx(context.UserNodeByID(u2), pap)
		if err := tx2.Reset(); err == nil {
			t.Fatal("expected unauthorized reset error")
		}

		tx1 := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		if err := tx1.Reset(); err != nil {
			t.Fatalf("Reset() error = %v", err)
		}
	})

	t.Run("serialize", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		ua2, _ := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		u2, _ := pap.Modify().Graph().CreateUser("u2", []int64{ua2})
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New(accessright.AdminWildcard.String())); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}

		tx2 := pdp.NewPDPTx(context.UserNodeByID(u2), pap)
		if _, err := tx2.Serialize(json.JSONSerializer{}); err == nil {
			t.Fatal("expected unauthorized serialize error")
		}

		tx1 := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		if _, err := tx1.Serialize(json.JSONSerializer{}); err != nil {
			t.Fatalf("Serialize() error = %v", err)
		}
	})

	t.Run("privilegesOnNodesCreatedInPC", func(t *testing.T) {
		pap := newPDPTestPAP(t)
		pc1, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
		ua1, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		u1, _ := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminPolicyClasses.NodeID(), accessright.New(accessright.AdminGraphWildcard.String())); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}

		tx := pdp.NewPDPTx(context.UserNodeByID(u1), pap)
		oa1, err := tx.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		if err != nil {
			t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
		}
		if _, err := tx.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1}); err != nil {
			t.Fatalf("CreateObjectAttribute(oa2) error = %v", err)
		}
	})
}

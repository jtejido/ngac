package bootstrap_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/epp"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/pdp/bootstrap"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestPMLBootstrapperWithSuper(t *testing.T) {
	t.Run("bootstrap_createsAssociationsAndObligations_WHenDeleteSuperIsFalse", func(t *testing.T) {
		pap, err := coremempap.New()
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		if err := pap.Bootstrap(bootstrap.NewPMLBootstrapperWithSuper("")); err != nil {
			t.Fatalf("Bootstrap(PMLBootstrapperWithSuper) error = %v", err)
		}

		obligations, err := pap.Query().Obligations().GetObligations()
		if err != nil {
			t.Fatalf("GetObligations() error = %v", err)
		}
		if len(obligations) != 3 {
			t.Fatalf("GetObligations() len = %d, want %d", len(obligations), 3)
		}

		superNode, err := pap.Query().Graph().GetNodeByName("@super")
		if err != nil {
			t.Fatalf("GetNodeByName(@super) error = %v", err)
		}
		associations, err := pap.Query().Graph().GetAssociationsWithSource(superNode.GetID())
		if err != nil {
			t.Fatalf("GetAssociationsWithSource(@super) error = %v", err)
		}
		if len(associations) != 2 {
			t.Fatalf("GetAssociationsWithSource(@super) len = %d, want %d", len(associations), 2)
		}
	})

	t.Run("bootstrap_associationCreated_whenUAOrOAOrAssignmentIsCreated", func(t *testing.T) {
		pap := newBootstrapTestPAP(t)
		if err := pap.Bootstrap(bootstrap.NewPMLBootstrapperWithSuper(`
create pc "pc1"
create ua "ua1" in ["pc1"]
create oa "oa1" in ["pc1"]
create oa "oa3" in ["pc1"]
`)); err != nil {
			t.Fatalf("Bootstrap(PMLBootstrapperWithSuper) error = %v", err)
		}

		engine := pdp.NewPDP(pap)
		processor := epp.NewEPP(engine, pap.PAP)
		processor.SubscribeTo(engine)

		pcID := util.ID("pc1")
		oa1ID := util.ID("oa1")
		oa3ID := util.ID("oa3")
		superID := util.ID("super")

		if _, err := engine.RunTx(policyctx.UserNodeByID(superID), func(tx *pdp.PDPTx) (any, error) {
			if _, err := tx.Modify().Graph().CreateObjectAttribute("oa2", []int64{pcID}); err != nil {
				return nil, err
			}
			if _, err := tx.Modify().Graph().CreateUserAttribute("ua2", []int64{pcID}); err != nil {
				return nil, err
			}
			return nil, tx.Modify().Graph().Assign(oa3ID, []int64{oa1ID})
		}); err != nil {
			t.Fatalf("RunTx(super create/assign) error = %v", err)
		}

		superUAID := util.ID("@super")
		actual, err := pap.Query().Graph().GetAssociationsWithSource(superUAID)
		if err != nil {
			t.Fatalf("GetAssociationsWithSource(@super) error = %v", err)
		}
		if len(actual) != 4 {
			t.Fatalf("GetAssociationsWithSource(@super) len = %d, want %d", len(actual), 4)
		}

		requireAssociationContains(t, actual, papgraph.NewAssociation(util.ID("@super"), admin.PMAdminBaseOA.NodeID(), accessright.New("admin:*")))
		requireAssociationContains(t, actual, papgraph.NewAssociation(util.ID("@super"), util.ID("@pm_admin_users"), accessright.New("admin:*")))
		requireAssociationContains(t, actual, papgraph.NewAssociation(util.ID("@super"), util.ID("oa2"), accessright.New("admin:*")))
		requireAssociationContains(t, actual, papgraph.NewAssociation(util.ID("@super"), util.ID("ua2"), accessright.New("admin:*")))
	})

	t.Run("bootstrap_ok_whenSuperNodeUsedInProvidedPML", func(t *testing.T) {
		pap := newBootstrapTestPAP(t)

		if err := pap.Bootstrap(bootstrap.NewPMLBootstrapperWithSuper(`
create pc "pc1"
create ua "ua1" in ["pc1"]
assign "super" to ["ua1"]
`)); err != nil {
			t.Fatalf("Bootstrap(PMLBootstrapperWithSuper) error = %v", err)
		}

		descendants, err := pap.Query().Graph().GetAdjacentDescendants(util.ID("super"))
		if err != nil {
			t.Fatalf("GetAdjacentDescendants(super) error = %v", err)
		}
		found := false
		for _, descendant := range descendants {
			if descendant == util.ID("ua1") {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("GetAdjacentDescendants(super) = %v, want to contain ua1", descendants)
		}
	})
}

func newBootstrapTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()

	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func requireAssociationContains(t *testing.T, associations []papgraph.Association, want papgraph.Association) {
	t.Helper()

	for _, association := range associations {
		if association.Source() != want.Source() || association.Target() != want.Target() {
			continue
		}
		if len(association.AccessRightSet()) != len(want.AccessRightSet()) {
			continue
		}
		matches := true
		for right := range want.AccessRightSet() {
			if !association.AccessRightSet().Contains(right) {
				matches = false
				break
			}
		}
		if matches {
			return
		}
	}

	t.Fatalf("association %#v not found in %#v", want, associations)
}

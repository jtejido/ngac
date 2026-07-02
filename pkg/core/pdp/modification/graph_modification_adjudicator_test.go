package modification_test

import (
	"reflect"
	"testing"

	coreevent "github.com/jtejido/ngac/pkg/core/common/event"
	"github.com/jtejido/ngac/pkg/core/epp"
	"github.com/jtejido/ngac/pkg/core/pap/graph"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestGraphModificationAdjudicator(t *testing.T) {
	t.Run("createPolicyClass", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		if _, err := okTx.Modify().Graph().CreatePolicyClass("test"); err != nil {
			t.Fatalf("CreatePolicyClass(test) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewCreatePolicyClassOp().GetName(),
			map[string]any{operation.NameParam.Name(): "test"},
		))
		requireNodeExistsByName(t, pap, "test")

		if _, err := failTx.Modify().Graph().CreatePolicyClass("test2"); err == nil {
			t.Fatal("CreatePolicyClass(test2) error = nil, want unauthorized")
		}
	})

	t.Run("createUserAttribute", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		if _, err := okTx.Modify().Graph().CreateUserAttribute("test", util.IDs("ua1")); err != nil {
			t.Fatalf("CreateUserAttribute(test) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewCreateUserAttributeOp().GetName(),
			map[string]any{operation.NameParam.Name(): "test", "descendants": []any{util.ID("ua1")}},
		))
		requireNodeExistsByName(t, pap, "test")

		if _, err := failTx.Modify().Graph().CreateUserAttribute("test2", util.IDs("ua1")); err == nil {
			t.Fatal("CreateUserAttribute(test2) error = nil, want unauthorized")
		}
	})

	t.Run("createObjectAttribute", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		if _, err := okTx.Modify().Graph().CreateObjectAttribute("test", util.IDs("oa1")); err != nil {
			t.Fatalf("CreateObjectAttribute(test) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewCreateObjectAttributeOp().GetName(),
			map[string]any{operation.NameParam.Name(): "test", "descendants": []any{util.ID("oa1")}},
		))
		requireNodeExistsByName(t, pap, "test")

		if _, err := failTx.Modify().Graph().CreateObjectAttribute("test2", util.IDs("oa1")); err == nil {
			t.Fatal("CreateObjectAttribute(test2) error = nil, want unauthorized")
		}
	})

	t.Run("createObject", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		if _, err := okTx.Modify().Graph().CreateObject("test", util.IDs("oa1")); err != nil {
			t.Fatalf("CreateObject(test) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewCreateObjectOp().GetName(),
			map[string]any{operation.NameParam.Name(): "test", "descendants": []any{util.ID("oa1")}},
		))
		requireNodeExistsByName(t, pap, "test")

		if _, err := failTx.Modify().Graph().CreateObject("test2", util.IDs("oa1")); err == nil {
			t.Fatal("CreateObject(test2) error = nil, want unauthorized")
		}
	})

	t.Run("createUser", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		if _, err := okTx.Modify().Graph().CreateUser("test", util.IDs("ua1")); err != nil {
			t.Fatalf("CreateUser(test) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewCreateUserOp().GetName(),
			map[string]any{operation.NameParam.Name(): "test", "descendants": []any{util.ID("ua1")}},
		))
		requireNodeExistsByName(t, pap, "test")

		if _, err := failTx.Modify().Graph().CreateUser("test2", util.IDs("ua1")); err == nil {
			t.Fatal("CreateUser(test2) error = nil, want unauthorized")
		}
	})

	t.Run("setNodeProperties", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		properties := map[string]string{"a": "b"}
		if err := okTx.Modify().Graph().SetNodeProperties(util.ID("o1"), properties); err != nil {
			t.Fatalf("SetNodeProperties(o1) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewSetNodePropertiesOp().GetName(),
			map[string]any{"id": util.ID("o1"), "properties": map[any]any{"a": "b"}},
		))
		node, err := pap.Query().Graph().GetNodeByName("o1")
		if err != nil {
			t.Fatalf("GetNodeByName(o1) error = %v", err)
		}
		if !reflect.DeepEqual(node.GetProperties(), properties) {
			t.Fatalf("GetNodeByName(o1).Properties = %v, want %v", node.GetProperties(), properties)
		}

		if err := failTx.Modify().Graph().SetNodeProperties(util.ID("o1"), properties); err == nil {
			t.Fatal("SetNodeProperties(o1) error = nil, want unauthorized")
		}
	})

	t.Run("deleteNodeOk", func(t *testing.T) {
		pap, subscriber, okTx, _ := newGraphModificationAdjudicatorFixture(t)
		if err := okTx.Modify().Graph().DeleteNode(util.ID("o1")); err != nil {
			t.Fatalf("DeleteNode(o1) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewDeleteNodeOp().GetName(),
			map[string]any{"id": util.ID("o1")},
		))
		requireNodeMissingByName(t, pap, "o1")
	})

	t.Run("deleteNodeFail", func(t *testing.T) {
		_, _, _, failTx := newGraphModificationAdjudicatorFixture(t)
		if err := failTx.Modify().Graph().DeleteNode(util.ID("pc1")); err == nil {
			t.Fatal("DeleteNode(pc1) error = nil, want unauthorized")
		}
	})

	t.Run("assign", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		if err := okTx.Modify().Graph().Assign(util.ID("o1"), util.IDs("oa2")); err != nil {
			t.Fatalf("Assign(o1 -> oa2) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewAssignOp().GetName(),
			map[string]any{"ascendant": util.ID("o1"), "descendants": []any{util.ID("oa2")}},
		))
		assertAscendant(t, pap, util.ID("o1"), util.ID("oa2"), true)

		if err := failTx.Modify().Graph().Assign(util.ID("o1"), util.IDs("oa1")); err == nil {
			t.Fatal("Assign(o1 -> oa1) error = nil, want unauthorized")
		}
	})

	t.Run("deassign", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		if err := okTx.Modify().Graph().Deassign(util.ID("u1"), util.IDs("ua1")); err != nil {
			t.Fatalf("Deassign(u1 -> ua1) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewDeassignOp().GetName(),
			map[string]any{"ascendant": util.ID("u1"), "descendants": []any{util.ID("ua1")}},
		))
		assertAscendant(t, pap, util.ID("u1"), util.ID("ua1"), false)

		if err := failTx.Modify().Graph().Deassign(util.ID("o1"), util.IDs("oa1")); err == nil {
			t.Fatal("Deassign(o1 -> oa1) error = nil, want unauthorized")
		}
	})

	t.Run("associate", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		rights := accessright.New("admin:graph:assignment:ascendant:create")
		if err := okTx.Modify().Graph().Associate(util.ID("ua1"), util.ID("ua3"), rights); err != nil {
			t.Fatalf("Associate(ua1 -> ua3) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewAssociateOp().GetName(),
			map[string]any{"ua": util.ID("ua1"), "target": util.ID("ua3"), "arset": []any{"admin:graph:assignment:ascendant:create"}},
		))
		associations, err := pap.Query().Graph().GetAssociationsWithSource(util.ID("ua1"))
		if err != nil {
			t.Fatalf("GetAssociationsWithSource(ua1) error = %v", err)
		}
		if !containsAssociation(associations, graph.NewAssociation(util.ID("ua1"), util.ID("ua3"), rights)) {
			t.Fatalf("association ua1 -> ua3 with %v not found in %v", rights, associations)
		}

		if err := failTx.Modify().Graph().Associate(util.ID("ua1"), util.ID("ua3"), rights); err == nil {
			t.Fatal("Associate(ua1 -> ua3) error = nil, want unauthorized")
		}
	})

	t.Run("dissociate", func(t *testing.T) {
		pap, subscriber, okTx, failTx := newGraphModificationAdjudicatorFixture(t)
		if err := okTx.Modify().Graph().Dissociate(util.ID("ua1"), util.ID("ua3")); err != nil {
			t.Fatalf("Dissociate(ua1 -> ua3) error = %v", err)
		}
		requireEventContextEqual(t, subscriber.EventContext(), coreevent.NewEventContext(
			obevent.NewEventContextUser("u1"),
			graphop.NewDissociateOp().GetName(),
			map[string]any{"ua": util.ID("ua1"), "target": util.ID("ua3")},
		))
		associations, err := pap.Query().Graph().GetAssociationsWithSource(util.ID("ua1"))
		if err != nil {
			t.Fatalf("GetAssociationsWithSource(ua1) error = %v", err)
		}
		if containsAssociation(associations, graph.NewAssociation(util.ID("ua1"), util.ID("ua3"), accessright.New("admin:*"))) {
			t.Fatalf("association ua1 -> ua3 with admin:* should be removed from %v", associations)
		}

		if err := failTx.Modify().Graph().Dissociate(util.ID("ua1"), util.ID("ua3")); err == nil {
			t.Fatal("Dissociate(ua1 -> ua3) error = nil, want unauthorized")
		}
	})

}

func newGraphModificationAdjudicatorFixture(t *testing.T) (*util.TestPAP, *testEventSubscriber, *pdp.PDPTx, *pdp.PDPTx) {
	t.Helper()

	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create pc "pc2"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create ua "ua3" in ["pc1"]
create ua "ua4" in ["pc1"]
create oa "oa1" in ["pc1"]
create oa "oa2" in ["pc1"]

associate "ua1" to "oa1" with ["admin:*"]
associate "ua1" to "oa2" with ["admin:*"]
associate "ua1" to PM_ADMIN_BASE_OA with ["admin:*"]
associate "ua3" to "ua1" with ["admin:*"]
associate "ua1" to "ua4" with ["admin:*"]
associate "ua1" to "ua3" with ["admin:*"]

create u "u1" in ["ua1", "ua3"]
create u "u2" in ["ua2"]
create o "o1" in ["oa1"]
`); err != nil {
		t.Fatalf("Execute(fixture PML) error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	processor := epp.NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	subscriber := &testEventSubscriber{}
	engine.AddEventSubscriber(subscriber)

	okTx := pdp.NewPDPTx(policyctx.UserNodeByName("u1"), pap, subscriber, processor)
	failTx := pdp.NewPDPTx(policyctx.UserNodeByName("u2"), pap, subscriber, processor)

	return pap, subscriber, okTx, failTx
}

func requireEventContextEqual(t *testing.T, got, want coreevent.EventContext) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("EventContext = %#v, want %#v", got, want)
	}
}

func requireNodeExistsByName(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if !exists {
		t.Fatalf("expected node %q to exist", name)
	}
}

func requireNodeMissingByName(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()
	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if exists {
		t.Fatalf("expected node %q to be missing", name)
	}
}

func assertAscendant(t *testing.T, pap *util.TestPAP, ascendant, descendant int64, want bool) {
	t.Helper()
	got, err := pap.Query().Graph().IsAscendant(ascendant, descendant)
	if err != nil {
		t.Fatalf("IsAscendant(%d, %d) error = %v", ascendant, descendant, err)
	}
	if got != want {
		t.Fatalf("IsAscendant(%d, %d) = %v, want %v", ascendant, descendant, got, want)
	}
}

func containsAssociation(associations []graph.Association, want graph.Association) bool {
	for _, association := range associations {
		if association.Source() != want.Source() || association.Target() != want.Target() {
			continue
		}
		if len(association.AccessRightSet()) != len(want.AccessRightSet()) {
			continue
		}
		match := true
		for right := range want.AccessRightSet() {
			if !association.AccessRightSet().Contains(right) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

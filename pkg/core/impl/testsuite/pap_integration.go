package testsuite

import (
	"reflect"
	"testing"

	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func RunPAPIntegration(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	pap := newPAP(t)

	if err := pap.Reset(); err != nil {
		t.Fatalf("Reset() error = %v", err)
	}
	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}

	pcID, _ := pap.Modify().Graph().CreatePolicyClass("pc1")
	uaID, _ := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pcID})
	oaID, _ := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pcID})
	userID, _ := pap.Modify().Graph().CreateUser("u1", []int64{uaID})
	objectID, _ := pap.Modify().Graph().CreateObject("o1", []int64{oaID})

	if err := pap.Modify().Graph().Associate(uaID, oaID, accessright.New("read", "write")); err != nil {
		t.Fatalf("Associate() error = %v", err)
	}
	if err := pap.Modify().Prohibitions().CreateNodeProhibition("p1", userID, accessright.New("write"), map[int64]struct{}{objectID: {}}, map[int64]struct{}{}, true); err != nil {
		t.Fatalf("CreateNodeProhibition() error = %v", err)
	}

	exists, err := pap.Query().Graph().NodeExistsByName("o1")
	if err != nil {
		t.Fatalf("NodeExistsByName(o1) error = %v", err)
	}
	if !exists {
		t.Fatal("expected o1 to exist")
	}

	associations, err := pap.Query().Graph().GetAssociationsWithSource(uaID)
	if err != nil {
		t.Fatalf("GetAssociationsWithSource() error = %v", err)
	}
	if len(associations) != 1 {
		t.Fatalf("expected 1 association, got %d", len(associations))
	}
	if !associations[0].AccessRightSet().Contains("read") || !associations[0].AccessRightSet().Contains("write") {
		t.Fatalf("expected read/write association, got %v", associations[0].AccessRightSet())
	}

	denied, err := pap.Query().Access().ComputeDeniedPrivileges(policyctx.UserNodeByID(userID), policyctx.TargetNodeByID(objectID))
	if err != nil {
		t.Fatalf("ComputeDeniedPrivileges() error = %v", err)
	}
	if !denied.Contains("write") {
		t.Fatalf("expected denied privileges to contain write, got %v", denied)
	}

	op := operation.NewOperation("runtime_op", typepkg.VOID_TYPE, nil, nil)
	op.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	if err := pap.Modify().Operations().CreateOperation(op); err != nil {
		t.Fatalf("CreateOperation(runtime_op) error = %v", err)
	}
	gotOp, err := pap.Query().Operations().GetOperation("runtime_op")
	if err != nil {
		t.Fatalf("GetOperation(runtime_op) error = %v", err)
	}
	if reflect.TypeOf(gotOp) != reflect.TypeOf(op) {
		t.Fatalf("GetOperation(runtime_op) type = %T, want %T", gotOp, op)
	}

	if err := pap.Modify().Obligations().CreateObligation(policyctx.UserNodeByID(userID), "obl1", event.NewEventPattern(struct{}{}, struct{}{}), response.NewObligationResponse("evt", nil)); err != nil {
		t.Fatalf("CreateObligation(obl1) error = %v", err)
	}
	obligations, err := pap.Query().Obligations().GetObligations()
	if err != nil {
		t.Fatalf("GetObligations() error = %v", err)
	}
	if len(obligations) != 1 || obligations[0].Name() != "obl1" {
		t.Fatalf("GetObligations() = %#v, want single obligation named obl1", obligations)
	}
}

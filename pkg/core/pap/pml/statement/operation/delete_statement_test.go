package operation

import (
	"testing"

	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obresponse "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestDeleteStatement(t *testing.T) {
	stmt1 := NewDeleteNodeStatement(stringLiteral("oa1"), false)
	stmt2 := NewDeleteProhibitionStatement(stringLiteral("p1"), false)
	stmt3 := NewDeleteObligationStatement(stringLiteral("o1"), false)
	stmt4 := NewDeleteOperationStatement(stringLiteral("f1"), false)

	pap := newOperationTestPAP(t)
	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{mustNodeID(t, pap, "ua1")}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
		t.Fatalf("CreateObjectAttribute(oa2) error = %v", err)
	}
	if err := pap.Modify().Obligations().CreateObligation(policyctx.UserNodeByID(mustNodeID(t, pap, "u1")), "o1", obevent.NewEventPattern(struct{}{}, struct{}{}), obresponse.NewObligationResponse("e", nil)); err != nil {
		t.Fatalf("CreateObligation(o1) error = %v", err)
	}
	if err := pap.Modify().Prohibitions().CreateNodeProhibition("p1", mustNodeID(t, pap, "ua1"), accessright.New("read"), map[int64]struct{}{}, map[int64]struct{}{mustNodeID(t, pap, "oa1"): {}}, true); err != nil {
		t.Fatalf("CreateNodeProhibition(p1) error = %v", err)
	}
	if err := pap.Modify().Operations().CreateOperation(newTestOperation("f1")); err != nil {
		t.Fatalf("CreateOperation(f1) error = %v", err)
	}

	execCtx := newExecutionContext(t, pap, "u1")
	for _, stmt := range []interface {
		Execute(any, any) (any, error)
	}{
		stmt2,
		stmt3,
		stmt4,
		stmt1,
	} {
		if _, err := stmt.Execute(execCtx, pap.PAP); err != nil {
			t.Fatalf("Execute(%T) error = %v", stmt, err)
		}
	}

	requireNodeExists(t, pap, "oa1", false)
	if _, err := pap.Query().Prohibitions().GetProhibition("p1"); err == nil {
		t.Fatal("GetProhibition(p1) error = nil, want does-not-exist error")
	}
	if exists, err := pap.Query().Obligations().ObligationExists("o1"); err != nil {
		t.Fatalf("ObligationExists(o1) error = %v", err)
	} else if exists {
		t.Fatal("ObligationExists(o1) = true, want false")
	}
	if exists, err := pap.Query().Operations().OperationExists("f1"); err != nil {
		t.Fatalf("OperationExists(f1) error = %v", err)
	} else if exists {
		t.Fatal("OperationExists(f1) = true, want false")
	}

	if got := stmt1.ToFormattedString(0); got != `delete node "oa1"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `delete node "oa1"`)
	}
	if got := stmt2.ToFormattedString(0); got != `delete prohibition "p1"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `delete prohibition "p1"`)
	}
	if got := stmt3.ToFormattedString(0); got != `delete obligation "o1"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `delete obligation "o1"`)
	}
	if got := stmt4.ToFormattedString(0); got != `delete operation "f1"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `delete operation "f1"`)
	}

	ifExistsNode := NewDeleteNodeStatement(stringLiteral("missing"), true)
	if _, err := ifExistsNode.Execute(execCtx, pap.PAP); err != nil {
		t.Fatalf("Execute(ifExists missing node) error = %v", err)
	}
	if got := ifExistsNode.ToFormattedString(0); got != `delete if exists node "missing"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `delete if exists node "missing"`)
	}
}

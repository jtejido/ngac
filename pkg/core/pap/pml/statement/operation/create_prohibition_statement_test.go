package operation

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

func TestCreateProhibitionStatement(t *testing.T) {
	t.Run("NodeProhibitionSuccess", func(t *testing.T) {
		stmt := NewNodeProhibitionStatement(
			stringLiteral("pro1"),
			stringLiteral("ua2"),
			stringArrayLiteral("read"),
			stringArrayLiteral("oa1"),
			stringArrayLiteral("oa2"),
			true,
		)

		pap := newOperationTestPAP(t)
		if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
			t.Fatalf("SetResourceAccessRights() error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
			t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
			t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateUser("u1", []int64{mustNodeID(t, pap, "ua2")}); err != nil {
			t.Fatalf("CreateUser(u1) error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
			t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
			t.Fatalf("CreateObjectAttribute(oa2) error = %v", err)
		}

		if _, err := stmt.Execute(newExecutionContext(t, pap, "u1"), pap.PAP); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		got, err := pap.Query().Prohibitions().GetProhibition("pro1")
		if err != nil {
			t.Fatalf("GetProhibition(pro1) error = %v", err)
		}
		if got.Name != "pro1" {
			t.Fatalf("Name = %q, want %q", got.Name, "pro1")
		}
	})

	t.Run("ProcessProhibitionSuccess", func(t *testing.T) {
		stmt := NewProcessProhibitionStatement(
			stringLiteral("pro2"),
			stringLiteral("u1"),
			stringLiteral("proc1"),
			stringArrayLiteral("read", "write"),
			stringArrayLiteral("oa1"),
			stringArrayLiteral("oa2"),
			false,
		)

		pap := newOperationTestPAP(t)
		if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")); err != nil {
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

		if _, err := stmt.Execute(newExecutionContext(t, pap, "u1"), pap.PAP); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		got, err := pap.Query().Prohibitions().GetProhibition("pro2")
		if err != nil {
			t.Fatalf("GetProhibition(pro2) error = %v", err)
		}
		if got.Name != "pro2" {
			t.Fatalf("Name = %q, want %q", got.Name, "pro2")
		}
	})

	t.Run("Formatting", func(t *testing.T) {
		nodeStmt := NewNodeProhibitionStatement(
			stringLiteral("pro1"),
			stringLiteral("ua2"),
			stringArrayLiteral("read"),
			stringArrayLiteral("oa1"),
			stringArrayLiteral("oa2"),
			true,
		)
		nodeWant := "create conj node prohibition \"pro1\"\n" +
			"deny \"ua2\"\n" +
			"arset [\"read\"]\n" +
			"include [\"oa1\"]\n" +
			"exclude [\"oa2\"]"
		if got := nodeStmt.ToFormattedString(0); got != nodeWant {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, nodeWant)
		}

		processStmt := NewProcessProhibitionStatement(
			stringLiteral("pro3"),
			stringLiteral("u1"),
			stringLiteral("proc1"),
			stringArrayLiteral("read", "write"),
			stringArrayLiteral("oa1"),
			stringArrayLiteral("oa2"),
			true,
		)
		processWant := "create conj process prohibition \"pro3\"\n" +
			"deny \"u1\" process \"proc1\"\n" +
			"arset [\"read\", \"write\"]\n" +
			"include [\"oa1\"]\n" +
			"exclude [\"oa2\"]"
		if got := processStmt.ToFormattedString(0); got != processWant {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, processWant)
		}
	})
}

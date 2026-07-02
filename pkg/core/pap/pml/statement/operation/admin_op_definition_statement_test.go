package operation_test

import (
	"errors"
	"testing"

	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestAdminOpDefinitionStatementWithChecks(t *testing.T) {
	input := `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
create ua "ua2" in ["pc1"]
create u "u2" in ["ua2"]
create oa "oa1" in ["pc1"]
associate "ua1" to "oa1" with ["admin:graph:assignment:ascendant:create"]

create o "o1" in ["oa1"]
create o "o2" in ["oa1"]
create o "o3" in ["oa1"]

@ReqCap({
    require ["admin:graph:assignment:ascendant:create"] on [a]
    require ["admin:graph:assignment:ascendant:create"] on b
    require ["admin:graph:assignment:ascendant:create"] on ["oa1"]
})
adminop op1(string a, []string b) {
    create PC "test"
}
`

	pap := newOperationStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByName("u1"), input); err != nil {
		t.Fatalf("ExecutePML(setup) error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	if _, err := engine.RunTx(policyctx.UserNodeByName("u1"), func(tx *pdp.PDPTx) (any, error) {
		return tx.ExecutePML(`op1(a="o1", b=["o2", "o3"])`)
	}); err != nil {
		t.Fatalf("RunTx(u1) error = %v", err)
	}
	requireOperationStatementNodeExists(t, pap, "test")

	_, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u2")), func(tx *pdp.PDPTx) (any, error) {
		return tx.ExecutePML(`op1(a="o1", b=["o2", "o3"])`)
	})
	var unauthorized *pdp.UnauthorizedException
	if !errors.As(err, &unauthorized) {
		t.Fatalf("RunTx(u2) error = %v, want UnauthorizedException", err)
	}
}

func TestAdminOpDefinitionStatementWithNoChecks(t *testing.T) {
	input := `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
create ua "ua2" in ["pc1"]
create u "u2" in ["ua2"]
create oa "oa1" in ["pc1"]
associate "ua1" to "oa1" with ["admin:graph:assignment:ascendant:create"]

create o "o1" in ["oa1"]
create o "o2" in ["oa1"]
create o "o3" in ["oa1"]

adminop op1(string a, []string b) {
    create PC a
}
`

	pap := newOperationStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByName("u1"), input); err != nil {
		t.Fatalf("ExecutePML(setup) error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	if _, err := engine.RunTx(policyctx.UserNodeByName("u1"), func(tx *pdp.PDPTx) (any, error) {
		return tx.ExecutePML(`op1(a="test1", b=["o2", "o3"])`)
	}); err != nil {
		t.Fatalf("RunTx(u1) error = %v", err)
	}
	requireOperationStatementNodeExists(t, pap, "test1")

	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u2")), func(tx *pdp.PDPTx) (any, error) {
		return tx.ExecutePML(`op1(a="test2", b=["o2", "o3"])`)
	}); err != nil {
		t.Fatalf("RunTx(u2) error = %v", err)
	}
	requireOperationStatementNodeExists(t, pap, "test2")
}

func newOperationStatementTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()

	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func requireOperationStatementNodeExists(t *testing.T, pap *util.TestPAP, name string) {
	t.Helper()

	exists, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if !exists {
		t.Fatalf("expected node %q to exist", name)
	}
}

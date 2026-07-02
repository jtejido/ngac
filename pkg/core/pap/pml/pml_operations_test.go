package pml_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/epp"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestCallOperationInObligationResponse(t *testing.T) {
	input := `
create PC "pc1"
create UA "ua1" in ["pc1"]
create UA "ua2" in ["pc1"]
create U "u1" in ["ua1", "ua2"]
associate "ua1" to "ua2" with ["*"]
create OA "oa1" in ["pc1"]
associate "ua1" to "oa1" with ["*"]
associate "ua1" to PM_ADMIN_POLICY_CLASSES with ["*"]

@ReqCap({
    require ["admin:graph:assignment:ascendant:create"] on ["oa1"]
})
adminop op1(string name) {
    create pc name
}

create obligation "ob1"
when any user
performs any operation
do(ctx) {
    name := ctx.opName
    if node_exists(node_name=name) {
        return
    }
    op1(name=ctx.opName)
}
`

	pap := newExecutionTestPAP(t)
	executePML(t, pap, input)

	engine := pdp.NewPDP(pap.MemoryPAP)
	processor := epp.NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.Modify().Graph().CreatePolicyClass("test2")
		return nil, err
	}); err != nil {
		t.Fatalf("RunTx() error = %v", err)
	}

	requireNodeExists(t, pap, "create_policy_class", "op1")
}

func TestCallRoutineInObligationResponse(t *testing.T) {
	input := `
create PC "pc1"
create UA "ua1" in ["pc1"]
create UA "ua2" in ["pc1"]
create U "u1" in ["ua1", "ua2"]
create OA "oa1" in ["pc1"]
associate "ua1" to "oa1" with ["*"]
associate "ua1" to "ua2" with ["*"]
associate "ua1" to PM_ADMIN_POLICY_CLASSES with ["*"]

routine op1(string name) {
    if !node_exists(node_name=name) {
        create pc name
    }
}

create obligation "ob1"
when any user
performs any operation
do(ctx) {
    op1(name="test")
}
`

	pap := newExecutionTestPAP(t)
	executePML(t, pap, input)

	engine := pdp.NewPDP(pap.MemoryPAP)
	processor := epp.NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.Modify().Graph().CreatePolicyClass("test2")
		return nil, err
	}); err != nil {
		t.Fatalf("RunTx() error = %v", err)
	}

	requireNodeExists(t, pap, "test", "test2")
}

func TestCallRoutineInOperationDoesNotTriggerObligationResponse(t *testing.T) {
	input := `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]

adminop op2() {
    routine1()
}

routine routine1() {
    op1()
}

adminop op1() {
    create pc "pc2"
}

create obligation "ob1"
when any user
performs "op1"
do(ctx) {
    create pc "pc3"
}
`

	pap := newExecutionTestPAP(t)
	executePML(t, pap, input)

	engine := pdp.NewPDP(pap.MemoryPAP)
	processor := epp.NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByID(util.ID("u1")), "op2", map[string]any{}); err != nil {
		t.Fatalf("AdjudicateOperation() error = %v", err)
	}

	requireNodeMissing(t, pap, "pc3")
}

func TestCallCustomOperationInRoutineDoesTriggerObligationResponse(t *testing.T) {
	input := `
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create u "u1" in ["ua1", "ua2"]
associate "ua1" to "ua2" with ["*"]
associate "ua1" to PM_ADMIN_BASE_OA with ["*"]

routine routine1() {
    op1()
}

adminop op1() {
    create pc "pc2"
}

create obligation "ob1"
when any user
performs "op1"
do(ctx) {
    create pc "pc3"
}
`

	pap := newExecutionTestPAP(t)
	executePML(t, pap, input)

	engine := pdp.NewPDP(pap.MemoryPAP)
	processor := epp.NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByID(util.ID("u1")), "routine1", map[string]any{}); err != nil {
		t.Fatalf("AdjudicateOperation() error = %v", err)
	}

	requireNodeExists(t, pap, "pc3")
}

func TestFunctionOnlyAllowsBasicStatements(t *testing.T) {
	input := `
function fail() {
    create pc "pc1"
}
`

	pap := newExecutionTestPAP(t)
	if _, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), input); err == nil {
		t.Fatal("ExecutePML() error = nil, want error")
	}
}

func TestFunctionOnlyAllowsFunctionInvokesOnly(t *testing.T) {
	input := `
adminop op1() {}

function fail() {
    op1()
}
`

	pap := newExecutionTestPAP(t)
	if _, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), input); err == nil {
		t.Fatal("ExecutePML() error = nil, want error")
	}
}

func TestFunctionInFunctionOk(t *testing.T) {
	input := `
function ok1() string {
    function ok2(string a) string {
        return a
    }
    return ok2(a="a") + ok2(a="b")
}

create pc ok1()
`

	pap := newExecutionTestPAP(t)
	executePML(t, pap, input)
	requireNodeExists(t, pap, "ab")
}

func TestRecursiveCall(t *testing.T) {
	input := `
adminop op1(string x) {
    create pc x
    if x == "end" {
        return
    }
    op1(x="end")
}

op1(x="start")
`

	pap := newExecutionTestPAP(t)
	executePML(t, pap, input)
	requireNodeExists(t, pap, "start", "end")
}

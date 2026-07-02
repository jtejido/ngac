package pml_test

import (
	"errors"
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

var (
	pmlTestArgA = param.NewFormalParameter("a", typepkg.STRING_TYPE)
	pmlTestArgB = param.NewFormalParameter("b", typepkg.ListOf(typepkg.STRING_TYPE))
	pmlTestArgC = param.NewFormalParameter("c", typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE))
)

func TestCallingNonPMLOperationAndRoutineFromPMLWithArgsAndReturnValue(t *testing.T) {
	pap := newExecutionTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
create u "u2" in ["ua1"]
associate "ua1" to PM_ADMIN_BASE_OA with ["admin:graph:assignment:ascendant:create"]

create conj node prohibition "pro1"
deny "u2"
arset ["admin:graph:assignment:ascendant:create"]
include [PM_ADMIN_BASE_OA]
`); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	required := []reqcap.RequiredCapability{
		reqcap.NewRequiredCapability(reqcap.NewRequiredPrivilegeOnNode(
			admin.PMAdminBaseOA.NodeName(),
			accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String()),
		)),
	}
	op1Base := operation.NewOperation("op1", typepkg.VOID_TYPE, []param.FormalParameter{pmlTestArgA, pmlTestArgB, pmlTestArgC}, required)
	op1 := op1Base.WithExecutor(
		func(pm modification.PolicyMachine, _ policyctx.UserContext, actualArgs arg.Args) (any, error) {
			aValue, err := actualArgs.Get(pmlTestArgA)
			if err != nil {
				return nil, err
			}
			if _, err := pm.Modify().Graph().CreatePolicyClass("1" + aValue.(string)); err != nil {
				return nil, err
			}

			bValue, err := actualArgs.Get(pmlTestArgB)
			if err != nil {
				return nil, err
			}
			for _, item := range bValue.([]any) {
				if _, err := pm.Modify().Graph().CreatePolicyClass("1" + item.(string)); err != nil {
					return nil, err
				}
			}

			cValue, err := actualArgs.Get(pmlTestArgC)
			if err != nil {
				return nil, err
			}
			for key, value := range cValue.(map[any]any) {
				if _, err := pm.Modify().Graph().CreatePolicyClass("1" + key.(string)); err != nil {
					return nil, err
				}
				if _, err := pm.Modify().Graph().CreatePolicyClass("1" + value.(string)); err != nil {
					return nil, err
				}
			}

			return nil, nil
		},
	)
	if err := pap.Modify().Operations().CreateOperation(op1); err != nil {
		t.Fatalf("CreateOperation(op1) error = %v", err)
	}

	routineBase := operation.NewOperation("routine1", typepkg.VOID_TYPE, []param.FormalParameter{pmlTestArgA, pmlTestArgB, pmlTestArgC}, nil)
	routine1 := &operation.Routine{Operation: *routineBase.WithExecutor(
		func(pm modification.PolicyMachine, userCtx policyctx.UserContext, actualArgs arg.Args) (any, error) {
			if tx, ok := pm.(*pdp.PDPTx); ok {
				return tx.ExecuteOperation(op1, userCtx, actualArgs)
			}
			if err := op1.CanExecute(pm, userCtx, actualArgs); err != nil {
				return nil, err
			}
			return op1.Execute(pm, userCtx, actualArgs)
		},
	)}
	if err := pap.Modify().Operations().CreateOperation(routine1); err != nil {
		t.Fatalf("CreateOperation(routine1) error = %v", err)
	}

	engine := pdp.NewPDP(pap.MemoryPAP)
	if _, err := engine.ExecutePML(policyctx.UserNodeByName("u1"), `op1(a="a", b=["b", "c"], c={"d": "e", "f": "g"})`); err != nil {
		t.Fatalf("ExecutePML(op1) error = %v", err)
	}
	requireNodeExists(t, pap, "1a", "1b", "1c", "1d", "1e", "1f", "1g")

	if _, err := engine.ExecutePML(policyctx.UserNodeByID(util.ID("u2")), `op1(a="a", b=["b", "c"], c={"d": "e", "f": "g"})`); err == nil {
		t.Fatal("ExecutePML(op1) error = nil, want UnauthorizedException")
	} else {
		var unauthorized *pdp.UnauthorizedException
		if !errors.As(err, &unauthorized) {
			t.Fatalf("ExecutePML(op1) error = %T, want *UnauthorizedException", err)
		}
	}

	if _, err := engine.ExecutePML(policyctx.UserNodeByName("u1"), `routine1(a="1", b=["2", "3"], c={"4": "5", "6": "7"})`); err != nil {
		t.Fatalf("ExecutePML(routine1) error = %v", err)
	}
	requireNodeExists(t, pap, "11", "12", "13", "14", "15", "16", "17")

	if _, err := engine.ExecutePML(policyctx.UserNodeByID(util.ID("u2")), `routine1(a="1", b=["2", "3"], c={"4": "5", "6": "7"})`); err == nil {
		t.Fatal("ExecutePML(routine1) error = nil, want UnauthorizedException")
	} else {
		var unauthorized *pdp.UnauthorizedException
		if !errors.As(err, &unauthorized) {
			t.Fatalf("ExecutePML(routine1) error = %T, want *UnauthorizedException", err)
		}
	}
}

func TestCallPMLOperationAndRoutineFromNonPML(t *testing.T) {
	pap := newExecutionTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
create u "u2" in ["ua1"]
associate "ua1" to PM_ADMIN_BASE_OA with ["admin:graph:assignment:ascendant:create"]

create conj node prohibition "pro1"
deny "u2"
arset ["admin:graph:assignment:ascendant:create"]
include [PM_ADMIN_BASE_OA]

@ReqCap({
    require ["admin:graph:assignment:ascendant:create"] on [PM_ADMIN_BASE_OA]
})
adminop op1(string a, []string b, map[string]string c) {
    create pc "1" + a

    foreach x in b {
        create pc "1" + x
    }

    foreach x, y in c {
        create pc "1" + x
        create pc "1" + y
    }
}

routine routine1(string a, []string b, map[string]string c) {
    op1(a=a, b=b, c=c)
}
`); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	engine := pdp.NewPDP(pap.MemoryPAP)
	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByName("u1"), "op1", map[string]any{
		"a": "a",
		"b": []string{"b", "c"},
		"c": map[string]string{"d": "e", "f": "g"},
	}); err != nil {
		t.Fatalf("AdjudicateOperation(op1) error = %v", err)
	}
	requireNodeExists(t, pap, "1a", "1b", "1c", "1d", "1e", "1f", "1g")

	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByID(util.ID("u2")), "op1", map[string]any{
		"a": "a",
		"b": []string{"b", "c"},
		"c": map[string]string{"d": "e", "f": "g"},
	}); err == nil {
		t.Fatal("AdjudicateOperation(op1) error = nil, want UnauthorizedException")
	} else {
		var unauthorized *pdp.UnauthorizedException
		if !errors.As(err, &unauthorized) {
			t.Fatalf("AdjudicateOperation(op1) error = %T, want *UnauthorizedException", err)
		}
	}

	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByName("u1"), "routine1", map[string]any{
		"a": "1",
		"b": []string{"2", "3"},
		"c": map[string]string{"4": "5", "6": "7"},
	}); err != nil {
		t.Fatalf("AdjudicateOperation(routine1) error = %v", err)
	}
	requireNodeExists(t, pap, "11", "12", "13", "14", "15", "16", "17")

	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByID(util.ID("u2")), "routine1", map[string]any{
		"a": "1",
		"b": []string{"2", "3"},
		"c": map[string]string{"4": "5", "6": "7"},
	}); err == nil {
		t.Fatal("AdjudicateOperation(routine1) error = nil, want UnauthorizedException")
	} else {
		var unauthorized *pdp.UnauthorizedException
		if !errors.As(err, &unauthorized) {
			t.Fatalf("AdjudicateOperation(routine1) error = %T, want *UnauthorizedException", err)
		}
	}
}

func TestEmptyValueIsCorrectlyAssignedTheOperationReturnType(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `
adminop op1() map[string]string {
    return {}
}

adminop op2(map[string]string a) {}

adminop op3() []string {
    return []
}

adminop op4([]string a) {}

op2(a=op1())
op4(a=op3())
`); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	pap2, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if _, err := pml.Execute(pap2.PAP, policyctx.UserNodeByID(-1), `
adminop op1() map[string]string {
    return {}
}

adminop op2(string a) {}

op2(op1())
`); err == nil {
		t.Fatal("ExecutePML() error = nil, want PMLCompilationException")
	} else {
		var compilationErr *pmlexception.PMLCompilationException
		if !errors.As(err, &compilationErr) {
			t.Fatalf("ExecutePML() error = %T, want *PMLCompilationException", err)
		}
	}
}

func TestReassignmentOfVariableType(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `
adminop op1() map[string]string {
    return {}
}

adminop op2(string s) {}

a := op1()
a = "test"
op2(s=a)
`); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
}

func TestReturnValueFromRootPMLInIfStatement(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	out, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `
adminop op1(string a) string {
    return a
}

if op1(a="a") == "a" {
    return "a"
}

return "b"
`)
	if err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
	if got := out; got != "a" {
		t.Fatalf("ExecutePML() = %#v, want %q", got, "a")
	}
}

func TestObligationMatchingFuncHasBasicAndQueryOperationsOnly(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `
adminop test() string { return "test" }

create obligation "o1"
when any user
performs "test" on () {
    a := get_adjacent_ascendants(node_name="123")
    b := test()
}
do(ctx) {
    create pc "pc1"
}
`)
	if err == nil {
		t.Fatal("ExecutePML() error = nil, want PMLCompilationException")
	}

	var compilationErr *pmlexception.PMLCompilationException
	if !errors.As(err, &compilationErr) {
		t.Fatalf("ExecutePML() error = %T, want *PMLCompilationException", err)
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "unknown operation 'test' in scope" {
		t.Fatalf("error message = %q, want %q", got, "unknown operation 'test' in scope")
	}
}

func TestQueryDefinitionStmt(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `
create pc "123"

adminop test() string { return "test" }

query q1() string {
    n := get_node(node_name="123")
    return test()
}
`)
	if err == nil {
		t.Fatal("ExecutePML() error = nil, want PMLCompilationException")
	}

	var compilationErr *pmlexception.PMLCompilationException
	if !errors.As(err, &compilationErr) {
		t.Fatalf("ExecutePML() error = %T, want *PMLCompilationException", err)
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "unknown operation 'test' in scope" {
		t.Fatalf("error message = %q, want %q", got, "unknown operation 'test' in scope")
	}
}

func TestPMLBlockReturnWithDifferentReturnTypes(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	out, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `
if node_exists(node_name="a") {
    return "a"
}

return true
`)
	if err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
	if got := out; got != true {
		t.Fatalf("ExecutePML() = %#v, want %t", got, true)
	}

	if _, err := pap.Modify().Graph().CreatePolicyClass("a"); err != nil {
		t.Fatalf("CreatePolicyClass(a) error = %v", err)
	}

	out, err = pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `
if node_exists(node_name="a") {
    return "a"
}

return true
`)
	if err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
	if got := out; got != "a" {
		t.Fatalf("ExecutePML() = %#v, want %q", got, "a")
	}
}

func TestIndexExpressionAsStatementCausesCompilationError(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `create pc "pc1"`); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `get_node(node_name="pc1")`); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), `get_node(node_name="pc1").name`); err == nil {
		t.Fatal("ExecutePML() error = nil, want PMLCompilationException")
	} else {
		var compilationErr *pmlexception.PMLCompilationException
		if !errors.As(err, &compilationErr) {
			t.Fatalf("ExecutePML() error = %T, want *PMLCompilationException", err)
		}
	}
}

func TestUsingKeywordsAsMapKeys(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	input := `
m := {}
x := [
    m.test,
    m.operation,
    m.check,
    m.routine,
    m.function,
    m.create,
    m.delete,
    m.rule,
    m.when,
    m.performs,
    m.on,
    m.in,
    m.do,
    m.any,
    m.intersection,
    m.union,
    m.process,
    m.assign,
    m.deassign,
    m.from,
    m.of,
    m.to,
    m.associate,
    m.and,
    m.with,
    m.dissociate,
    m.deny,
    m.prohibition,
    m.obligation,
    m.node,
    m.user,
    m.pc,
    m.oa,
    m.ua,
    m.o,
    m.u,
    m.break,
    m.default,
    m.map,
    m.else,
    m.const,
    m.if,
    m.range,
    m.continue,
    m.foreach,
    m.return,
    m.var,
    m.string,
    m.bool,
    m.void,
    m.array,
    m.nil,
    m.true,
    m.false,
    m.adminop,
    m.resourceop,
    m.query
]
`

	if _, err := pml.NewPMLCompiler().CompilePML(pap.PAP, input); err != nil {
		t.Fatalf("CompilePML() error = %v", err)
	}
}

func TestReqCap(t *testing.T) {
	pap := newExecutionTestPAP(t)
	if _, err := pml.Execute(pap.PAP, nil, `
set resource access rights ["read"]

create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
create oa "oa1" in ["pc1"]
create o "o1" in ["oa1"]
create oa "oa2" in ["pc1"]
create o "o2" in ["oa2"]

associate "ua1" to "oa1" with ["read"]
associate "ua1" to "oa2" with ["read"]

@ReqCap({
    require ["read"] on [file]
})
@ReqCap({
    require ["read"] on ["o2"]
})
resourceop read_file(@Node string file) { }
`); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	opAny, err := pap.Query().Operations().GetOperation("read_file")
	if err != nil {
		t.Fatalf("GetOperation(read_file) error = %v", err)
	}
	readFile, ok := opAny.(operation.Op)
	if !ok {
		t.Fatalf("GetOperation(read_file) type = %T, want operation.Op", opAny)
	}

	fileParam := readFile.GetFormalParameters()[0]
	if err := readFile.CanExecute(pap.PAP, policyctx.UserNodeByID(util.ID("u1")), arg.NewArgs().PutUnchecked(fileParam, "o1")); err != nil {
		t.Fatalf("CanExecute(o1) error = %v", err)
	}

	if err := pap.Modify().Graph().Dissociate(util.ID("ua1"), util.ID("oa1")); err != nil {
		t.Fatalf("Dissociate(ua1, oa1) error = %v", err)
	}

	if err := readFile.CanExecute(pap.PAP, policyctx.UserNodeByID(util.ID("u1")), arg.NewArgs().PutUnchecked(fileParam, "o1")); err != nil {
		t.Fatalf("CanExecute(o1 after dissociate) error = %v", err)
	}
}

package epp

import (
	"errors"
	"testing"

	coreevent "github.com/jtejido/ngac/pkg/core/common/event"
	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	opevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event/operation"
	subjectevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event/subject"
	obresponse "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	compilerpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	expression "github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literal "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmladmin "github.com/jtejido/ngac/pkg/core/pap/pml/operation/admin"
	pmlroutine "github.com/jtejido/ngac/pkg/core/pap/pml/operation/routine"
	"github.com/jtejido/ngac/pkg/core/pap/pml/scope"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	stmtop "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

var (
	eppArgA = param.NewFormalParameter("a", typepkg.STRING_TYPE)
	eppArgB = param.NewFormalParameter("b", typepkg.STRING_TYPE)
)

func TestCustomOperationEvent(t *testing.T) {
	pap := newEPPTestPAP(t)
	u1 := policyctx.UserNodeByName("u1")
	executePMLInEPPTest(t, pap.PAP, u1, `
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create u "u1" in ["ua1", "ua2"]
associate "ua1" to "ua2" with ["*"]

create oa "oa1" in ["pc1"]
create oa "oa2" in ["pc1"]

adminop op1(@Node string a, @Node string b) {
}

create obligation "obl1"
when any user
performs "op1" on (a, b) {
    return a == "oa1" && b == "oa1"
}
do(ctx) {
    create pc ctx.args.a + "pc1"
    create pc ctx.args.b + "pc2"
}
`)

	op2 := operation.NewAdminOperation("op2", typepkg.STRING_TYPE, []param.FormalParameter{eppArgA, eppArgB}, nil)
	op2.Operation.WithExecutor(func(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
		_ = p
		_ = userCtx
		_, _ = args.Get(eppArgA)
		_, _ = args.Get(eppArgB)
		return "", nil
	})
	if err := pap.Modify().Operations().CreateOperation(op2); err != nil {
		t.Fatalf("CreateOperation(op2) error = %v", err)
	}

	executePMLInEPPTest(t, pap.PAP, u1, `
create obligation "obl2"
when any user
performs "op2" on (a, b) {
    return a == "oa2" && b == "oa2"
}
do(ctx) {
    create pc ctx.args.a + "pc3"
    create pc ctx.args.b + "pc4"
}
`)

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if _, err := engine.AdjudicateOperation(u1, "op1", map[string]any{"a": "oa1", "b": "oa1"}); err != nil {
		t.Fatalf("AdjudicateOperation(op1 pre-admin) error = %v", err)
	}

	if err := pap.Modify().Graph().Associate(util.ID("ua1"), admin.PMAdminPolicyClasses.NodeID(), accessright.New("admin:*")); err != nil {
		t.Fatalf("Associate(ua1, PM_ADMIN_POLICY_CLASSES) error = %v", err)
	}

	if _, err := engine.AdjudicateOperation(u1, "op1", map[string]any{"a": "oa1", "b": "oa1"}); err != nil {
		t.Fatalf("AdjudicateOperation(op1) error = %v", err)
	}
	if _, err := engine.AdjudicateOperation(u1, "op2", map[string]any{"a": "oa2", "b": "oa2"}); err != nil {
		t.Fatalf("AdjudicateOperation(op2) error = %v", err)
	}

	requireEPPNodeExists(t, pap.PAP, "oa1pc1", "oa1pc2", "oa2pc3", "oa2pc4")
}

func TestResourceOperationEvent(t *testing.T) {
	pap := newEPPTestPAP(t)
	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]

set resource access rights ["read"]

@ReqCap({
    require ["read"] on [name]
})
resourceop read_file(@Node string name)

create oa "oa1" in ["pc1"]
create oa "oa2" in ["pc1"]

associate "ua1" to "oa1" with ["read"]
associate "ua1" to PM_ADMIN_POLICY_CLASSES with ["admin:*"]

create obligation "obl1"
when any user
performs "read_file" on (name) {
    return name == "oa1"
}
do(ctx) {
    create pc ctx.args.name + "pc1"
}
`)

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByID(util.ID("u1")), "read_file", map[string]any{"name": "oa1"}); err != nil {
		t.Fatalf("AdjudicateOperation(read_file) error = %v", err)
	}

	requireEPPNodeMissing(t, pap.PAP, "oa1pc1")
}

func TestEPP(t *testing.T) {
	pap := newEPPTestPAP(t)
	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create oa "oa1" in ["pc1"]
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create u "u1" in ["ua1", "ua2"]
associate "ua1" to "ua2" with ["*"]
associate "ua1" to "oa1" with ["*"]
associate "ua1" to PM_ADMIN_POLICY_CLASSES with ["*"]
create obligation "test"
when any user
performs "create_object_attribute" on (descendants) {
    return contains(arr=descendants, element=id(name="oa1"))
}
do(evtCtx) {
    create PC "pc2"
}
`)

	requireEPPNodeExists(t, pap.PAP, "pc1", "oa1")

	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.Modify().Graph().CreateObjectAttribute("oa2", util.IDs("oa1"))
		return nil, err
	}); err != nil {
		t.Fatalf("RunTx(create oa2) error = %v", err)
	}

	requireEPPNodeExists(t, pap.PAP, "pc2")
}

func TestAccessingEventContextInResponse(t *testing.T) {
	pap := newEPPTestPAP(t)
	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create u "u1" in ["ua1", "ua2"]
associate "ua1" to "ua2" with ["*"]
create oa "oa1" in ["pc1"]

associate "ua1" to "oa1" with ["admin:*"]
associate "ua1" to PM_ADMIN_BASE_OA with ["admin:*"]

create obligation "test"
when any user
performs "create_object_attribute" on (descendants) {
    return contains(arr=descendants, element=id(name="oa1"))
}
do(ctx) {
    name := ctx.opName
    create PC name

    name = ctx.args.name
    create PC name + "_test"
    set properties of name + "_test" to {"key": name}

    userCtx := ctx["user"]
    create PC ctx["user"] + "_test"
}
`)

	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.Modify().Graph().CreateObjectAttribute("oa2", util.IDs("oa1"))
		return nil, err
	}); err != nil {
		t.Fatalf("RunTx(create oa2) error = %v", err)
	}

	requireEPPNodeExists(t, pap.PAP, "pc1", "create_object_attribute", "oa2_test", "u1_test")
}

func TestErrorInEPPResponse(t *testing.T) {
	pap := newEPPTestPAP(t)
	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	if err := pap.RunTx(func(tx *corepap.PAP) error {
		_, err := tx.Modify().Graph().CreatePolicyClass("pc1")
		if err != nil {
			return err
		}
		_, err = tx.Modify().Graph().CreateUserAttribute("ua1", util.IDs("pc1"))
		if err != nil {
			return err
		}
		_, err = tx.Modify().Graph().CreateUserAttribute("ua2", util.IDs("pc1"))
		if err != nil {
			return err
		}
		if err := tx.Modify().Graph().Associate(util.ID("ua2"), util.ID("ua1"), accessright.New("*")); err != nil {
			return err
		}
		if err := tx.Modify().Graph().Associate(util.ID("ua2"), admin.PMAdminBaseOA.NodeID(), accessright.New("*")); err != nil {
			return err
		}
		_, err = tx.Modify().Graph().CreateObjectAttribute("oa1", util.IDs("pc1"))
		if err != nil {
			return err
		}
		_, err = tx.Modify().Graph().CreateUser("u1", util.IDs("ua1", "ua2"))
		if err != nil {
			return err
		}
		_, err = tx.Modify().Graph().CreateObject("o1", util.IDs("oa1"))
		if err != nil {
			return err
		}
		if err := tx.Modify().Graph().Associate(util.ID("ua1"), admin.PMAdminBaseOA.NodeID(), accessright.New(accessright.AdminObligationCreate.String())); err != nil {
			return err
		}
		if err := tx.Modify().Graph().Associate(util.ID("ua1"), util.ID("oa1"), accessright.New(accessright.AdminGraphNodeCreate.String())); err != nil {
			return err
		}
		return tx.Modify().Graph().Associate(util.ID("ua1"), admin.PMAdminBaseOA.NodeID(), accessright.New("*"))
	}); err != nil {
		t.Fatalf("RunTx(setup) error = %v", err)
	}

	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(policy *pdp.PDPTx) (any, error) {
		return nil, policy.Modify().Obligations().CreateObligation(
			policyctx.UserNodeByID(util.ID("u1")),
			"test",
			obevent.NewEventPattern(
				subjectevent.NewAnySubjectPattern(),
				opevent.NewMatchesOperationPattern(accessright.AdminGraphNodeCreate.String()),
			),
			obresponse.NewObligationResponse("evtCtx", []any{
				stmtop.NewCreateNonPCStatement(
					literal.NewStringLiteralExpression("o2"),
					commonnode.O,
					literal.NewArrayLiteralExpression([]expression.Expression{literal.NewStringLiteralExpression("oa1")}, typepkg.STRING_TYPE),
				),
				stmtop.NewCreatePolicyClassStatement(literal.NewStringLiteralExpression("pc1")),
			}),
		)
	}); err != nil {
		t.Fatalf("RunTx(create obligation) error = %v", err)
	}

	eventCtx := coreevent.NewEventContext(
		obevent.NewEventContextUser("u1"),
		accessright.AdminGraphNodeCreate.String(),
		map[string]any{
			"name":        util.ID("oa2"),
			"descendants": []int64{util.ID("pc1")},
		},
	)

	processor.ProcessEvent(eventCtx)

	requireEPPNodeMissing(t, pap.PAP, "o2", "pc2")
}

func TestCustomOperationInResponse(t *testing.T) {
	pap := newEPPTestPAP(t)
	testFunc := pmladmin.NewPMLAdminOperation("testFunc", typepkg.VOID_TYPE, []param.FormalParameter{}, nil)
	testFunc.Operation.WithExecutor(func(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
		_ = userCtx
		_ = args
		_, err := p.Modify().Graph().CreatePolicyClass("test")
		return nil, err
	})
	if err := pap.Modify().Operations().CreateOperation(testFunc); err != nil {
		t.Fatalf("CreateOperation(testFunc) error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create u "u1" in ["ua1", "ua2"]
create oa "oa1" in ["pc1"]

associate "ua1" to "ua2" with ["*"]
associate "ua1" to "oa1" with ["admin:*"]
associate "ua1" to PM_ADMIN_POLICY_CLASSES with ["admin:graph:*"]

create obligation "test"
when any user
performs "create_object_attribute" on (descendants) {
    return contains(arr=descendants, element=id(name="oa1"))
}
do(evtCtx) {
    testFunc()
}
`)

	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.Modify().Graph().CreateObjectAttribute("oa2", util.IDs("oa1"))
		return nil, err
	}); err != nil {
		t.Fatalf("RunTx(create oa2) error = %v", err)
	}

	requireEPPNodeExists(t, pap.PAP, "test")
}

func TestReturnInResponse(t *testing.T) {
	pap := newEPPTestPAP(t)
	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)

	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create u "u1" in ["ua1", "ua2"]
create oa "oa1" in ["pc1"]

associate "ua1" to "ua2" with ["*"]
associate "ua1" to "oa1" with ["admin:*"]
associate "ua1" to PM_ADMIN_POLICY_CLASSES with ["admin:graph:node:create"]

create obligation "test"
when any user
performs "create_object_attribute" on (descendants) {
    return contains(arr=descendants, element=id(name="oa1"))
}
do(evtCtx) {
    if true {
        return
    }

    create PC "test"
}
`)

	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.Modify().Graph().CreateObjectAttribute("oa2", util.IDs("oa1"))
		return nil, err
	}); err != nil {
		t.Fatalf("RunTx(create oa2) error = %v", err)
	}

	requireEPPNodeMissing(t, pap.PAP, "test")
}

func TestErrorInResponseOperation(t *testing.T) {
	input := `
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create ua "ua3" in ["pc1"]
create u "u1" in ["ua1", "ua3"]
create u "u2" in ["ua2"]
create oa "oa1" in ["pc1"]
associate "ua1" to "ua3" with ["*"]
associate "ua1" to "oa1" with ["admin:*"]
associate "ua1" to PM_ADMIN_POLICY_CLASSES with ["admin:*"]

@ReqCap({
    require ["admin:graph:assignment:ascendant:create"] on ["oa1"]
})
adminop op1() {
    create pc "test_pc"
}

routine routine1() {
    create o "o1" in ["oa1"]
}

create obligation "obl1"
when any user
performs "create_policy_class"
do(ctx) {
    op1()
    routine1()
}
`

	pap := newEPPTestPAP(t)
	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	processor.SubscribeTo(engine)
	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u1"), input)
	if _, err := engine.RunTx(policyctx.UserNodeByName("u1"), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.Modify().Graph().CreatePolicyClass("u1_pc")
		return nil, err
	}); err != nil {
		t.Fatalf("RunTx(create u1_pc) error = %v", err)
	}
	requireEPPNodeExists(t, pap.PAP, "test_pc", "o1", "u1_pc")

	if err := pap.Reset(); err != nil {
		t.Fatalf("Reset() error = %v", err)
	}
	engine2 := pdp.NewPDP(pap)
	processor = NewEPP(engine2, pap.PAP)
	processor.SubscribeTo(engine2)
	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u2"), input)

	if _, err := engine2.RunTx(policyctx.UserNodeByID(util.ID("u2")), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.Modify().Graph().CreatePolicyClass("u2_pc")
		return nil, err
	}); err == nil {
		t.Fatal("RunTx(create u2_pc) error = nil, want UnauthorizedException")
	} else {
		var unauthorized *pdp.UnauthorizedException
		if !errors.As(err, &unauthorized) {
			t.Fatalf("RunTx(create u2_pc) error = %T, want *UnauthorizedException", err)
		}
	}
	requireEPPNodeMissing(t, pap.PAP, "test_pc", "o1", "u1_pc")
}

func TestUserAttributesMatches(t *testing.T) {
	eventPattern := obevent.NewEventPattern(
		subjectevent.NewSubjectPattern(subjectevent.NewInSubjectPatternExpression(literal.NewStringLiteralExpression("ua2"))),
		opevent.AnyOperationPattern{},
	)

	pap := setupMatcherPAP(t)
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{util.ID("ua1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(util.ID("ua2"), util.ID("ua1"), accessright.New("*")); err != nil {
		t.Fatalf("Associate(ua2, ua1) error = %v", err)
	}

	userCtx := policyctx.AnonymousUserByIDs(map[int64]struct{}{util.ID("ua2"): {}})
	eventCtx, err := coreevent.EventContextFromUserContext(pap.PAP, userCtx, "assign", map[string]any{"ascendant": "a", "descendants": []string{"b"}})
	if err != nil {
		t.Fatalf("EventContextFromUserContext() error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if !actual {
		t.Fatal("matches() = false, want true")
	}
}

func TestUserAttributesNotMatches(t *testing.T) {
	eventPattern := obevent.NewEventPattern(
		subjectevent.NewSubjectPattern(subjectevent.NewInSubjectPatternExpression(literal.NewStringLiteralExpression("ua1"))),
		opevent.AnyOperationPattern{},
	)

	pap := setupMatcherPAP(t)
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{util.ID("ua1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(util.ID("ua2"), util.ID("ua1"), accessright.New("*")); err != nil {
		t.Fatalf("Associate(ua2, ua1) error = %v", err)
	}

	userCtx := policyctx.AnonymousUserByIDs(map[int64]struct{}{util.ID("ua2"): {}})
	eventCtx, err := coreevent.EventContextFromUserContext(pap.PAP, userCtx, "assign", map[string]any{"ascendant": "a", "descendants": []string{"b"}})
	if err != nil {
		t.Fatalf("EventContextFromUserContext() error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if actual {
		t.Fatal("matches() = true, want false")
	}
}

func TestOperationMatches(t *testing.T) {
	eventPattern := obevent.NewEventPattern(subjectevent.NewAnySubjectPattern(), opevent.AnyOperationPattern{})
	pap := setupMatcherPAP(t)
	userCtx := policyctx.UserNodeByID(util.ID("u1"))
	eventCtx, err := coreevent.EventContextFromUserContext(pap.PAP, userCtx, "assign", map[string]any{"ascendant": "a", "descendants": []string{"b"}})
	if err != nil {
		t.Fatalf("EventContextFromUserContext() error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if !actual {
		t.Fatal("matches() = false, want true")
	}
}

func TestOperationDoesNotMatch(t *testing.T) {
	eventPattern := obevent.NewEventPattern(subjectevent.NewAnySubjectPattern(), opevent.NewMatchesOperationPattern("op1"))
	pap := newEPPTestPAP(t)
	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
`)

	userCtx := policyctx.UserNodeByID(util.ID("u1"))
	eventCtx, err := coreevent.EventContextFromUserContext(pap.PAP, userCtx, "assign", map[string]any{"ascendant": "a", "descendants": []string{"b"}})
	if err != nil {
		t.Fatalf("EventContextFromUserContext() error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if actual {
		t.Fatal("matches() = true, want false")
	}
}

func TestUserDoesNotMatch(t *testing.T) {
	eventPattern := obevent.NewEventPattern(
		subjectevent.NewSubjectPattern(subjectevent.NewUsernamePatternExpression(literal.NewStringLiteralExpression("u2"))),
		opevent.AnyOperationPattern{},
	)
	pap := newEPPTestPAP(t)
	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByName("u1"), `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
`)
	userCtx := policyctx.UserNodeByID(util.ID("u1"))
	eventCtx, err := coreevent.EventContextFromUserContext(pap.PAP, userCtx, "assign", map[string]any{"ascendant": "a", "descendants": []string{"b"}})
	if err != nil {
		t.Fatalf("EventContextFromUserContext() error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if actual {
		t.Fatal("matches() = true, want false")
	}
}

func TestUserAndProcessMatch(t *testing.T) {
	eventPattern := obevent.NewEventPattern(
		subjectevent.NewSubjectPattern(subjectevent.NewLogicalSubjectPatternExpression(
			subjectevent.NewUsernamePatternExpression(literal.NewStringLiteralExpression("u1")),
			subjectevent.NewProcessSubjectPatternExpression(literal.NewStringLiteralExpression("p1")),
			false,
		)),
		opevent.AnyOperationPattern{},
	)
	pap := newEPPTestPAP(t)
	eventCtx := coreevent.NewEventContext(obevent.NewEventContextUserWithProcess("u1", "p1"), "assign", map[string]any{"ascendant": "a", "descendants": []string{"b"}})
	userCtx := policyctx.UserNodeByID(util.ID("u1"))

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if !actual {
		t.Fatal("matches() = false, want true")
	}
}

func TestUserMatchesProcessDoesNotMatch(t *testing.T) {
	eventPattern := obevent.NewEventPattern(
		subjectevent.NewSubjectPattern(subjectevent.NewLogicalSubjectPatternExpression(
			subjectevent.NewUsernamePatternExpression(literal.NewStringLiteralExpression("u1")),
			subjectevent.NewProcessSubjectPatternExpression(literal.NewStringLiteralExpression("p1")),
			false,
		)),
		opevent.AnyOperationPattern{},
	)
	pap := newEPPTestPAP(t)
	eventCtx := coreevent.NewEventContext(obevent.NewEventContextUserWithProcess("u1", "p2"), "assign", map[string]any{"ascendant": "a", "descendants": []string{"b"}})
	userCtx := policyctx.UserNodeByIDWithProcess(util.ID("u1"), "p2")

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if !actual {
		t.Fatal("matches() = false, want true")
	}
}

func TestUserAndProcessDoNotMatch(t *testing.T) {
	eventPattern := obevent.NewEventPattern(
		subjectevent.NewSubjectPattern(subjectevent.NewLogicalSubjectPatternExpression(
			subjectevent.NewUsernamePatternExpression(literal.NewStringLiteralExpression("u2")),
			subjectevent.NewProcessSubjectPatternExpression(literal.NewStringLiteralExpression("p1")),
			false,
		)),
		opevent.AnyOperationPattern{},
	)
	pap := newEPPTestPAP(t)
	eventCtx := coreevent.NewEventContext(obevent.NewEventContextUserWithProcess("u1", "p2"), "assign", map[string]any{"ascendant": util.ID("a"), "descendants": []int64{util.ID("b")}})
	userCtx := policyctx.UserNodeByID(util.ID("u1"))

	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if actual {
		t.Fatal("matches() = true, want false")
	}
}

func TestArgsMatch(t *testing.T) {
	memoryPAP, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	compileScope, err := scope.NewCompileScope(memoryPAP.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	if err := compileScope.AddVariable("ascendant", compilerpkg.NewVariable("ascendant", typepkg.LONG_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(ascendant) error = %v", err)
	}
	compiled, err := pml.NewPMLCompiler().CompilePMLWithScope(memoryPAP.PAP, compileScope, `return name(id=ascendant) == "a"`)
	if err != nil {
		t.Fatalf("CompilePMLWithScope() error = %v", err)
	}
	eventPattern := obevent.NewEventPattern(
		subjectevent.NewSubjectPattern(subjectevent.NewUsernamePatternExpression(literal.NewStringLiteralExpression("u1"))),
		opevent.NewMatchesOperationPatternWithOnPattern("assign", opevent.NewOnPattern(
			[]string{"ascendant"},
			pmlroutine.NewPMLStmtsRoutine("", typepkg.BOOLEAN_TYPE, []param.FormalParameter{graphop.AssignAscendantParam, graphop.AssignDescendantsParam}, pmlstatement.NewPMLStatementBlockFromSlice(compiled)),
		)),
	)

	pap := setupMatcherPAP(t)
	if _, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{util.ID("pc1")}); err != nil {
		t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObjectAttribute("b", []int64{util.ID("oa1")}); err != nil {
		t.Fatalf("CreateObjectAttribute(b) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObjectAttribute("a", []int64{util.ID("oa1")}); err != nil {
		t.Fatalf("CreateObjectAttribute(a) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(util.ID("ua1"), util.ID("oa1"), accessright.New("read")); err != nil {
		t.Fatalf("Associate(ua1, oa1) error = %v", err)
	}

	userCtx := policyctx.UserNodeByID(util.ID("u1"))
	eventCtx, err := coreevent.EventContextFromUserContext(pap.PAP, userCtx, "assign", map[string]any{"ascendant": util.ID("a"), "descendants": []int64{util.ID("b")}})
	if err != nil {
		t.Fatalf("EventContextFromUserContext() error = %v", err)
	}
	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if !actual {
		t.Fatal("matches() = false, want true")
	}
}

func TestArgsDoNotMatch(t *testing.T) {
	memoryPAP, err := coremempap.New()
	if err != nil {
		t.Fatalf("New error = %v", err)
	}
	compileScope, err := scope.NewCompileScope(memoryPAP.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	if err := compileScope.AddVariable("ascendant", compilerpkg.NewVariable("ascendant", typepkg.LONG_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(ascendant) error = %v", err)
	}
	compiled, err := pml.NewPMLCompiler().CompilePMLWithScope(memoryPAP.PAP, compileScope, `return name(id=ascendant) == "b"`)
	if err != nil {
		t.Fatalf("CompilePMLWithScope() error = %v", err)
	}
	eventPattern := obevent.NewEventPattern(
		subjectevent.NewSubjectPattern(subjectevent.NewUsernamePatternExpression(literal.NewStringLiteralExpression("u1"))),
		opevent.NewMatchesOperationPatternWithOnPattern("e1", opevent.NewOnPattern(
			[]string{"ascendant", "descendants"},
			pmlroutine.NewPMLStmtsRoutine("", typepkg.BOOLEAN_TYPE, []param.FormalParameter{graphop.AssignAscendantParam, graphop.AssignDescendantsParam}, pmlstatement.NewPMLStatementBlockFromSlice(compiled)),
		)),
	)

	pap := setupMatcherPAP(t)
	userCtx := policyctx.UserNodeByID(util.ID("u1"))
	eventCtx, err := coreevent.EventContextFromUserContext(pap.PAP, userCtx, "assign", map[string]any{"ascendant": "a", "descendants": []string{"b"}})
	if err != nil {
		t.Fatalf("EventContextFromUserContext() error = %v", err)
	}
	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(userCtx, tx, eventCtx, execCtx, eventPattern)
	})
	if actual {
		t.Fatal("matches() = true, want false")
	}
}

func TestSubsetArgsDoMatch(t *testing.T) {
	input := `
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create ua "ua3" in ["pc1"]
create u "u1" in ["ua2", "ua3"]
create u "test" in ["ua1"]
associate "ua2" to "ua1" with ["*"]
associate "ua3" to "ua2" with ["*"]

create obligation "1"
when any user
performs "assign" on (ascendant) {
    return ascendant == id(name="test")
}
do(ctx) {
}
`

	pap := newEPPTestPAP(t)
	executePMLInEPPTest(t, pap.PAP, policyctx.UserNodeByID(util.ID("u1")), input)
	ob, err := pap.Query().Obligations().GetObligation("1")
	if err != nil {
		t.Fatalf("GetObligation(1) error = %v", err)
	}
	engine := pdp.NewPDP(pap)
	processor := NewEPP(engine, pap.PAP)
	userCtx := policyctx.UserNodeByID(util.ID("u1"))
	actual := runEPPMatch(t, engine, userCtx, func(tx *pdp.PDPTx) (bool, error) {
		execCtx, err := tx.BuildExecutionContext(userCtx)
		if err != nil {
			return false, err
		}
		return processor.matches(
			userCtx,
			tx,
			coreevent.NewEventContext(obevent.NewEventContextUser("u1"), "assign", map[string]any{
				"ascendant":   util.ID("test"),
				"descendants": []int64{util.ID("ua2")},
			}),
			execCtx,
			ob.EventPattern(),
		)
	})
	if !actual {
		t.Fatal("matches() = false, want true")
	}
}

func newEPPTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func executePMLInEPPTest(t *testing.T, papRuntime *corepap.PAP, user policyctx.UserContext, input string) {
	t.Helper()
	if _, err := pml.Execute(papRuntime, user, input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
}

func setupMatcherPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap := newEPPTestPAP(t)
	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{util.ID("pc1")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{util.ID("ua1")}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	return pap
}

func runEPPMatch(t *testing.T, engine *pdp.PDP, user policyctx.UserContext, fn func(*pdp.PDPTx) (bool, error)) bool {
	t.Helper()
	out, err := engine.RunTx(user, func(tx *pdp.PDPTx) (any, error) {
		return fn(tx)
	})
	if err != nil {
		t.Fatalf("RunTx() error = %v", err)
	}
	return out.(bool)
}

func requireEPPNodeExists(t *testing.T, papRuntime *corepap.PAP, names ...string) {
	t.Helper()
	for _, name := range names {
		exists, err := papRuntime.Query().Graph().NodeExistsByName(name)
		if err != nil {
			t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
		}
		if !exists {
			t.Fatalf("expected node %q to exist", name)
		}
	}
}

func requireEPPNodeMissing(t *testing.T, papRuntime *corepap.PAP, names ...string) {
	t.Helper()
	for _, name := range names {
		exists, err := papRuntime.Query().Graph().NodeExistsByName(name)
		if err != nil {
			t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
		}
		if exists {
			t.Fatalf("expected node %q to not exist", name)
		}
	}
}

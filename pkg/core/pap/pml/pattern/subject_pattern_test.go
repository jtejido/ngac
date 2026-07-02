package pattern

import (
	"testing"

	coreevent "github.com/jtejido/ngac/pkg/core/common/event"
	"github.com/jtejido/ngac/pkg/core/epp"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obeventsubject "github.com/jtejido/ngac/pkg/core/pap/obligation/event/subject"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestSubjectPattern(t *testing.T) {
	papInstance := newPatternTestPAP(t)
	executionContext, err := pmlcontext.NewExecutionContext(nil, papInstance.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}

	pattern := obeventsubject.SubjectPattern{}
	if matched, err := pattern.Matches(obevent.NewEventContextUser("test"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(any) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(any) = false, want true")
	}

	pattern = obeventsubject.NewSubjectPattern(obeventsubject.NewUsernamePatternExpression(literalexpr.NewStringLiteralExpression("test")))
	if matched, err := pattern.Matches(obevent.NewEventContextUser("test"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(test) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(test) = false, want true")
	}
	if matched, err := pattern.Matches(obevent.NewEventContextUser("test1"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(test1) error = %v", err)
	} else if matched {
		t.Fatal("Matches(test1) = true, want false")
	}
}

func TestPML(t *testing.T) {
	papInstance := newPatternTestPAP(t)

	pc1, err := papInstance.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	ua1, err := papInstance.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	ua2, err := papInstance.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	if _, err := papInstance.Modify().Graph().CreateUser("u1", []int64{ua1, ua2}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	if _, err := papInstance.Modify().Graph().CreateUser("u2", []int64{ua2}); err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}

	executionContext, err := pmlcontext.NewExecutionContext(nil, papInstance.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}

	pmlInput := `
create obligation "ob1"
when any user
performs any operation
do(ctx) { }
`
	stmt := compileTestCreateObligationStatement(t, papInstance, pmlInput)
	if !stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Equal(obeventsubject.SubjectPattern{}) {
		t.Fatalf("SubjectPattern(any) = %#v, want zero-value any pattern", stmt.EventPattern().SubjectPattern)
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u1"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(any user) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(any user) = false, want true")
	}

	pmlInput = `
create obligation "ob1"
    when user "u1"
    performs any operation
    do(ctx) { }
`
	stmt = compileTestCreateObligationStatement(t, papInstance, pmlInput)
	wantUser := obeventsubject.NewSubjectPattern(obeventsubject.NewUsernamePatternExpression(literalexpr.NewStringLiteralExpression("u1")))
	if !stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Equal(wantUser) {
		t.Fatalf("SubjectPattern(user) = %#v, want %#v", stmt.EventPattern().SubjectPattern, wantUser)
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u1"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(user u1) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(user u1) = false, want true")
	}

	pmlInput = `
create obligation "ob1"
    when user "u1" || user "u2"
    performs any operation
    do(ctx) { }
`
	stmt = compileTestCreateObligationStatement(t, papInstance, pmlInput)
	wantLogicalOr := obeventsubject.NewSubjectPattern(obeventsubject.NewLogicalSubjectPatternExpression(
		obeventsubject.NewUsernamePatternExpression(literalexpr.NewStringLiteralExpression("u1")),
		obeventsubject.NewUsernamePatternExpression(literalexpr.NewStringLiteralExpression("u2")),
		false,
	))
	if !stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Equal(wantLogicalOr) {
		t.Fatalf("SubjectPattern(logical or) = %#v, want %#v", stmt.EventPattern().SubjectPattern, wantLogicalOr)
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u1"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(logical or u1) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(logical or u1) = false, want true")
	}

	pmlInput = `
create obligation "ob1"
    when user "u1" && user in "ua2"
    performs any operation
    do(ctx) { }
`
	stmt = compileTestCreateObligationStatement(t, papInstance, pmlInput)
	wantLogicalAnd := obeventsubject.NewSubjectPattern(obeventsubject.NewLogicalSubjectPatternExpression(
		obeventsubject.NewUsernamePatternExpression(literalexpr.NewStringLiteralExpression("u1")),
		obeventsubject.NewInSubjectPatternExpression(literalexpr.NewStringLiteralExpression("ua2")),
		true,
	))
	if !stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Equal(wantLogicalAnd) {
		t.Fatalf("SubjectPattern(logical and) = %#v, want %#v", stmt.EventPattern().SubjectPattern, wantLogicalAnd)
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u1"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(logical and u1) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(logical and u1) = false, want true")
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u2"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(logical and u2) error = %v", err)
	} else if matched {
		t.Fatal("Matches(logical and u2) = true, want false")
	}

	pmlInput = `
create obligation "ob1"
    when !user in "ua1"
    performs any operation
    do(ctx) { }
`
	stmt = compileTestCreateObligationStatement(t, papInstance, pmlInput)
	wantNegate := obeventsubject.NewSubjectPattern(obeventsubject.NewNegateSubjectPatternExpression(
		obeventsubject.NewInSubjectPatternExpression(literalexpr.NewStringLiteralExpression("ua1")),
	))
	if !stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Equal(wantNegate) {
		t.Fatalf("SubjectPattern(negate) = %#v, want %#v", stmt.EventPattern().SubjectPattern, wantNegate)
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u1"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(negate u1) error = %v", err)
	} else if matched {
		t.Fatal("Matches(negate u1) = true, want false")
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u2"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(negate u2) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(negate u2) = false, want true")
	}

	pmlInput = `
create obligation "ob1"
    when (user "u1" && user in "ua2") || user "u2"
    performs any operation
    do(ctx) { }
`
	stmt = compileTestCreateObligationStatement(t, papInstance, pmlInput)
	wantParen := obeventsubject.NewSubjectPattern(obeventsubject.NewLogicalSubjectPatternExpression(
		obeventsubject.NewParenSubjectPatternExpression(
			obeventsubject.NewLogicalSubjectPatternExpression(
				obeventsubject.NewUsernamePatternExpression(literalexpr.NewStringLiteralExpression("u1")),
				obeventsubject.NewInSubjectPatternExpression(literalexpr.NewStringLiteralExpression("ua2")),
				true,
			),
		),
		obeventsubject.NewUsernamePatternExpression(literalexpr.NewStringLiteralExpression("u2")),
		false,
	))
	if !stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Equal(wantParen) {
		t.Fatalf("SubjectPattern(paren) = %#v, want %#v", stmt.EventPattern().SubjectPattern, wantParen)
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u1"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(paren u1) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(paren u1) = false, want true")
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUser("u2"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(paren u2) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(paren u2) = false, want true")
	}

	pmlInput = `
create obligation "ob1"
    when process "p1"
    performs any operation
    do(ctx) { }
`
	stmt = compileTestCreateObligationStatement(t, papInstance, pmlInput)
	wantProcess := obeventsubject.NewSubjectPattern(obeventsubject.NewProcessSubjectPatternExpression(literalexpr.NewStringLiteralExpression("p1")))
	if !stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Equal(wantProcess) {
		t.Fatalf("SubjectPattern(process) = %#v, want %#v", stmt.EventPattern().SubjectPattern, wantProcess)
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUserWithProcess("u1", "p1"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(process p1) error = %v", err)
	} else if !matched {
		t.Fatal("Matches(process p1) = false, want true")
	}
	if matched, err := stmt.EventPattern().SubjectPattern.(obeventsubject.SubjectPattern).Matches(obevent.NewEventContextUserWithProcess("u1", "p2"), executionContext, papInstance.PAP); err != nil {
		t.Fatalf("Matches(process p2) error = %v", err)
	} else if matched {
		t.Fatal("Matches(process p2) = true, want false")
	}
}

func TestInPatternWhenUserDoesNotMatch(t *testing.T) {
	pmlInput := `
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua3" in ["pc1"]
create ua "ua2" in ["pc1"]
create u "u1" in ["ua1", "ua3"]
create u "u2" in ["ua2"]

associate "ua1" to "ua2" with ["*"]
associate "ua1" to "ua3" with ["*"]
associate "ua1" to PM_ADMIN_BASE_OA with ["*"]

create obligation "ob1"
    when user in "ua2"
    performs any operation
    do(ctx) {
        create pc "test"
    }
`

	papInstance := newPatternTestPAP(t)
	if _, err := pml.Execute(papInstance.PAP, policyctx.UserNodeByName("u1"), pmlInput); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	engine := pdp.NewPDP(papInstance.PAP)
	processor := epp.NewEPP(engine, papInstance.PAP)
	processor.ProcessEvent(coreevent.NewEventContext(
		obevent.NewEventContextUser("u1"),
		"test",
		map[string]any{},
	))

	exists, err := papInstance.Query().Graph().NodeExistsByName("test")
	if err != nil {
		t.Fatalf("NodeExistsByName(test) error = %v", err)
	}
	if exists {
		t.Fatal("NodeExistsByName(test) = true, want false")
	}
}

func newPatternTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()

	papInstance, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return papInstance
}

func compileTestCreateObligationStatement(t *testing.T, papInstance *util.TestPAP, input string) statementoperation.CreateObligationStatement {
	t.Helper()

	compiled, err := pml.NewPMLCompiler().CompilePML(papInstance.PAP, input)
	if err != nil {
		t.Fatalf("CompilePML() error = %v", err)
	}
	if len(compiled) != 1 {
		t.Fatalf("CompilePML() statement count = %d, want 1", len(compiled))
	}
	stmt, ok := compiled[0].(statementoperation.CreateObligationStatement)
	if !ok {
		t.Fatalf("compiled[0] type = %T, want CreateObligationStatement", compiled[0])
	}
	return stmt
}

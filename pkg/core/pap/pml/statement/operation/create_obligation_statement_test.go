package operation

import (
	"testing"

	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obeventop "github.com/jtejido/ngac/pkg/core/pap/obligation/event/operation"
	obeventsubject "github.com/jtejido/ngac/pkg/core/pap/obligation/event/subject"
	obresponse "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestCreateObligationStatement(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		eventPattern := obevent.NewEventPattern(
			obeventsubject.NewAnySubjectPattern(),
			obeventop.NewMatchesOperationPattern("e1"),
		)
		stmt := NewCreateObligationStatement(
			stringLiteral("o1"),
			eventPattern,
			obresponse.NewObligationResponse("evtCtx", []any{
				NewCreatePolicyClassStatement(stringLiteral("pc2")),
			}),
		)

		pap := newOperationTestPAP(t)
		if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
			t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{mustNodeID(t, pap, "pc1")}); err != nil {
			t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateUser("u2", []int64{mustNodeID(t, pap, "ua2")}); err != nil {
			t.Fatalf("CreateUser(u2) error = %v", err)
		}

		if _, err := stmt.Execute(newExecutionContext(t, pap, "u2"), pap.PAP); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}

		actual, err := pap.Query().Obligations().GetObligation("o1")
		if err != nil {
			t.Fatalf("GetObligation(o1) error = %v", err)
		}
		if actual.Author() != policyctx.UserNodeByID(mustNodeID(t, pap, "u2")) {
			t.Fatalf("Author() = %v, want %v", actual.Author(), policyctx.UserNodeByID(mustNodeID(t, pap, "u2")))
		}
		if got := eventPatternToString(0, actual.EventPattern()); got != "when any user\nperforms \"e1\" on () {\n    return true\n}" {
			t.Fatalf("eventPatternToString() = %q", got)
		}
		if actual.Response().EventContextVariable != "evtCtx" {
			t.Fatalf("EventContextVariable = %q, want %q", actual.Response().EventContextVariable, "evtCtx")
		}
	})

	t.Run("ToFormattedString", func(t *testing.T) {
		stmt := NewCreateObligationStatement(
			stringLiteral("obl1"),
			obevent.NewEventPattern(
				obeventsubject.NewAnySubjectPattern(),
				obeventop.NewMatchesOperationPattern("e1"),
			),
			obresponse.NewObligationResponse("evtCtx", []any{
				NewCreatePolicyClassStatement(stringLiteral("pc2")),
			}),
		)

		want := "create obligation \"obl1\"\n" +
			"when any user\n" +
			"performs \"e1\" on () {\n" +
			"    return true\n" +
			"}\n" +
			"do (evtCtx) {\n" +
			"    create PC \"pc2\"\n" +
			"}"
		if got := stmt.ToFormattedString(0); got != want {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, want)
		}
	})
}

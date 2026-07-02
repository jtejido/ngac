package testsuite

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obresponse "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func RunObligationsQuerierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("GetObligations", func(t *testing.T) {
		pap := newPAP(t)
		authorID := setupObligationAuthorFixture(t, pap)

		ob1 := newTestObligation("obl1", authorID)
		ob2 := newTestObligation("label2", authorID)
		ob3 := newTestObligation("label3", authorID)

		createTestObligation(t, pap, ob1)
		createTestObligation(t, pap, ob2)
		createTestObligation(t, pap, ob3)

		obligations, err := pap.Query().Obligations().GetObligations()
		requireNoErr(t, err)
		if len(obligations) != 3 {
			t.Fatalf("expected 3 obligations, got %d", len(obligations))
		}

		for _, got := range obligations {
			switch got.Name() {
			case ob1.Name():
				requireObligationEqual(t, ob1, got)
			case ob2.Name():
				requireObligationEqual(t, ob2, got)
			case ob3.Name():
				requireObligationEqual(t, ob3, got)
			default:
				t.Fatalf("unexpected obligation %q", got.Name())
			}
		}
	})

	t.Run("GetObligationDoesNotExist", func(t *testing.T) {
		pap := newPAP(t)
		_, err := pap.Query().Obligations().GetObligation("test")
		requireErrorAs[*exception.ObligationDoesNotExistException](t, err)
	})

	t.Run("GetObligation", func(t *testing.T) {
		pap := newPAP(t)
		authorID := setupObligationAuthorFixture(t, pap)

		ob1 := newTestObligation("obl1", authorID)
		ob2 := newTestObligation("label2", authorID)
		ob3 := newTestObligation("label3", authorID)

		createTestObligation(t, pap, ob1)
		createTestObligation(t, pap, ob2)
		createTestObligation(t, pap, ob3)

		got, err := pap.Query().Obligations().GetObligation(ob1.Name())
		requireNoErr(t, err)
		requireObligationEqual(t, ob1, *got)
	})
}

func setupObligationAuthorFixture(t *testing.T, pap *corepap.PAP) int64 {
	t.Helper()
	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	requireNoErr(t, err)
	ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	requireNoErr(t, err)
	userID, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	requireNoErr(t, err)
	return userID
}

func newTestObligation(name string, authorID int64) obligation.Obligation {
	return obligation.NewObligation(
		policyctx.UserNodeByID(authorID),
		name,
		obevent.NewEventPattern("subject_pattern", "test_event"),
		obresponse.NewObligationResponse("evtCtx", []any{"create_policy_class:test_pc"}),
	)
}

func createTestObligation(t *testing.T, pap *corepap.PAP, ob obligation.Obligation) {
	t.Helper()
	requireNoErr(t, pap.Modify().Obligations().CreateObligation(ob.Author(), ob.Name(), ob.EventPattern(), ob.Response()))
}

func requireObligationEqual(t *testing.T, expected, actual obligation.Obligation) {
	t.Helper()
	if expected.Author() != actual.Author() {
		t.Fatalf("expected author %v, got %v", expected.Author(), actual.Author())
	}
	if expected.Name() != actual.Name() {
		t.Fatalf("expected name %q, got %q", expected.Name(), actual.Name())
	}
	if expected.EventPattern() != actual.EventPattern() {
		t.Fatalf("expected event pattern %v, got %v", expected.EventPattern(), actual.EventPattern())
	}
	if expected.Response().EventContextVariable != actual.Response().EventContextVariable {
		t.Fatalf("expected event context variable %q, got %q", expected.Response().EventContextVariable, actual.Response().EventContextVariable)
	}
	if len(expected.Response().Statements) != len(actual.Response().Statements) {
		t.Fatalf("expected %d response statements, got %d", len(expected.Response().Statements), len(actual.Response().Statements))
	}
	for i := range expected.Response().Statements {
		if expected.Response().Statements[i] != actual.Response().Statements[i] {
			t.Fatalf("expected statement %v, got %v", expected.Response().Statements[i], actual.Response().Statements[i])
		}
	}
}

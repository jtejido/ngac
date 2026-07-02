package pml_test

import (
	"errors"
	"testing"

	coreevent "github.com/jtejido/ngac/pkg/core/common/event"
	"github.com/jtejido/ngac/pkg/core/epp"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestElseIfNotAllPathsReturn(t *testing.T) {
	input := `
adminop fun(string a) string {
    if a == "a" {
        return "a"
    } else if a == "b" {
        return "b"
    }
}
`

	pap := newExecutionTestPAP(t)
	_, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), input)
	var compilationErr *pmlexception.PMLCompilationException
	if !errors.As(err, &compilationErr) {
		t.Fatalf("ExecutePML() error = %v, want PMLCompilationException", err)
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "not all conditional paths return" {
		t.Fatalf("error message = %q, want %q", got, "not all conditional paths return")
	}
}

func TestElseAllPathsReturn(t *testing.T) {
	input := `
adminop fun(string a) string {
    if a == "a" {
        return "a"
    } else if a == "b" {
        return "b"
    } else {
        return "c"
    }
}
`

	pap := newExecutionTestPAP(t)
	if _, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
}

func TestElseWithNoElseIfAllPathsReturn(t *testing.T) {
	input := `
adminop fun(string a) string {
    if a == "a" {
        return "a"
    } else {
        return "b"
    }
}
`

	pap := newExecutionTestPAP(t)
	if _, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
}

func TestResourceOperationCheckBlock(t *testing.T) {
	input := `
set resource access rights ["read"]
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]

@ReqCap({
    require ["read"] on [PM_ADMIN_BASE_OA]
})
resourceop res1() {
}
`

	pap := newExecutionTestPAP(t)
	if _, err := executePMLWithError(pap, policyctx.UserNodeByID(-1), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	opAny, err := pap.Query().Operations().GetOperation("res1")
	if err != nil {
		t.Fatalf("GetOperation(res1) error = %v", err)
	}
	res1, ok := opAny.(interface {
		operation.Op
		SetCtx(any)
	})
	if !ok {
		t.Fatalf("GetOperation(res1) type = %T, want PML resource operation", opAny)
	}
	execCtx, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByID(util.ID("u1")), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	res1.SetCtx(execCtx)

	engine := pdp.NewPDP(pap.MemoryPAP)
	_, err = engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(tx *pdp.PDPTx) (any, error) {
		_, err := tx.ExecuteOperation(res1, policyctx.UserNodeByID(util.ID("u1")), arg.NewArgs())
		return nil, err
	})
	var unauthorized *pdp.UnauthorizedException
	if !errors.As(err, &unauthorized) {
		t.Fatalf("RunTx() error = %v, want UnauthorizedException", err)
	}
}

func TestWhenArgAddedToEventCtxArgIsAvailableInObligationResponse(t *testing.T) {
	input := `
create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
associate "ua1" to PM_ADMIN_POLICY_CLASSES with ["*"]

@EventCtx(a, b, string c)
resourceop op1(string a, string b)

create obligation "o1"
when any user
performs "op1" on (a, b, c) {
    return c == "test"
}
do(ctx) {
    create pc "pc2"
}
`

	pap := newExecutionTestPAP(t)
	if _, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	engine := pdp.NewPDP(pap.MemoryPAP)
	if _, err := engine.AdjudicateOperation(policyctx.UserNodeByID(util.ID("u1")), "op1", map[string]any{"a": "a", "b": "b"}); err != nil {
		t.Fatalf("AdjudicateOperation() error = %v", err)
	}

	processor := epp.NewEPP(engine, pap.PAP)
	processor.ProcessEvent(coreevent.NewEventContext(
		obevent.NewEventContextUser("u1"),
		"op1",
		map[string]any{"a": "a", "b": "b", "c": "test"},
	))

	exists, err := pap.Query().Graph().NodeExistsByName("pc2")
	if err != nil {
		t.Fatalf("NodeExistsByName(pc2) error = %v", err)
	}
	if !exists {
		t.Fatal("expected node pc2 to exist")
	}
}

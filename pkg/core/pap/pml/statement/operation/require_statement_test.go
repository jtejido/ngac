package operation

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

func TestRequireStatementExecute(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass() error = %v", err)
	}
	ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1}); err != nil {
		t.Fatalf("CreateObject(o1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObject("o2", []int64{oa1}); err != nil {
		t.Fatalf("CreateObject(o2) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u2", []int64{ua2}); err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New(accessright.AdminGraphAssignmentAscendantCreate.String(), accessright.AdminGraphAssignmentDescendantCreate.String())); err != nil {
		t.Fatalf("Associate() error = %v", err)
	}

	authorizedCtx, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByName("u1"), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext(u1) error = %v", err)
	}
	unauthorizedCtx, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByName("u2"), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext(u2) error = %v", err)
	}

	stmt := NewRequireStatement(
		literalexpr.NewArrayLiteralExpression([]expression.Expression{
			literalexpr.NewStringLiteralExpression(accessright.AdminGraphAssignmentAscendantCreate.String()),
		}, typepkg.STRING_TYPE),
		literalexpr.NewArrayLiteralExpression([]expression.Expression{
			literalexpr.NewStringLiteralExpression("o1"),
			literalexpr.NewStringLiteralExpression("o2"),
		}, typepkg.STRING_TYPE),
	)
	if _, err := stmt.Execute(authorizedCtx, pap.PAP); err != nil {
		t.Fatalf("Execute(authorized) error = %v", err)
	}
	if _, err := stmt.Execute(unauthorizedCtx, pap.PAP); err == nil {
		t.Fatal("Execute(unauthorized) error = nil, want unauthorized")
	} else if _, ok := err.(*pdpunauth.UnauthorizedException); !ok {
		t.Fatalf("Execute(unauthorized) error = %T, want *UnauthorizedException", err)
	}

	emptyStmt := NewRequireStatement(
		literalexpr.NewArrayLiteralExpression([]expression.Expression{}, typepkg.STRING_TYPE),
		literalexpr.NewArrayLiteralExpression([]expression.Expression{
			literalexpr.NewStringLiteralExpression("o1"),
		}, typepkg.STRING_TYPE),
	)
	if _, err := emptyStmt.Execute(authorizedCtx, pap.PAP); err != nil {
		t.Fatalf("Execute(empty authorized) error = %v", err)
	}
	if _, err := emptyStmt.Execute(unauthorizedCtx, pap.PAP); err == nil {
		t.Fatal("Execute(empty unauthorized) error = nil, want unauthorized")
	} else if _, ok := err.(*pdpunauth.UnauthorizedException); !ok {
		t.Fatalf("Execute(empty unauthorized) error = %T, want *UnauthorizedException", err)
	}
}

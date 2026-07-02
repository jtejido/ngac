package operation_test

import (
	"errors"
	"strings"
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	papop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	adminop "github.com/jtejido/ngac/pkg/core/pap/pml/operation/admin"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

func TestPMLReqCapAndSignatureRequiredCapabilityFuncToFormattedString(t *testing.T) {
	requireStmt := makeRequireStatement([]string{"read"}, []string{"oa1"})
	block := pmlstatement.NewPMLStatementBlock(requireStmt)
	function := pmloperation.NewPMLRequiredCapabilityFunc(block)

	actual0 := function.ToFormattedString(0)
	if actual0 != "@ReqCap({\n    require [\"read\"] on [\"oa1\"]\n})" {
		t.Fatalf("ToFormattedString(0) = %q, want %q", actual0, "@ReqCap({\n    require [\"read\"] on [\"oa1\"]\n})")
	}

	actual1 := function.ToFormattedString(1)
	if actual1 != "@ReqCap({\n        require [\"read\"] on [\"oa1\"]\n    })" {
		t.Fatalf("ToFormattedString(1) = %q, want %q", actual1, "@ReqCap({\n        require [\"read\"] on [\"oa1\"]\n    })")
	}
}

func TestPMLReqCapAndSignatureRequiredCapabilityFuncIsSatisfied(t *testing.T) {
	pap := newReqCapTestPAP(t)
	executeReqCapPML(t, pap, `
set resource access rights ["read", "write"]
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create oa "oa1" in ["pc1"]
associate "ua1" to "oa1" with ["read"]
create u "u1" in ["ua1"]
create u "u2" in ["ua2"]
`)

	requireStmt := makeRequireStatement([]string{"read"}, []string{"oa1"})
	block := pmlstatement.NewPMLStatementBlock(requireStmt)
	function := pmloperation.NewPMLRequiredCapabilityFunc(block)

	ok, err := function.IsSatisfied(pap.PAP, policyctx.UserNodeByName("u1"), arg.NewArgs())
	if err != nil {
		t.Fatalf("IsSatisfied(u1) error = %v", err)
	}
	if !ok {
		t.Fatal("IsSatisfied(u1) = false, want true")
	}

	ok, err = function.IsSatisfied(pap.PAP, policyctx.UserNodeByName("u2"), arg.NewArgs())
	if err != nil {
		t.Fatalf("IsSatisfied(u2) error = %v", err)
	}
	if ok {
		t.Fatal("IsSatisfied(u2) = true, want false")
	}
}

func TestPMLReqCapAndSignatureOperationSignatureToFormattedStringWithReqCap(t *testing.T) {
	requireStmt := makeRequireStatement([]string{"read"}, []string{"oa1"})
	block := pmlstatement.NewPMLStatementBlock(requireStmt)
	function := pmloperation.NewPMLRequiredCapabilityFunc(block)

	signature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeAdminOp,
		"op1",
		typepkg.VOID_TYPE,
		nil,
		[]reqcap.RequiredCapability{function},
	)

	actual := signature.ToFormattedString(0)
	if !strings.HasPrefix(actual, "@ReqCap(") {
		t.Fatalf("ToFormattedString(0) prefix = %q, want @ReqCap(...)", actual)
	}
	if !strings.Contains(actual, "adminop op1()") {
		t.Fatalf("ToFormattedString(0) = %q, want to contain %q", actual, "adminop op1()")
	}

	actual = signature.ToFormattedString(1)
	if !strings.HasPrefix(actual, "    @ReqCap(") {
		t.Fatalf("ToFormattedString(1) prefix = %q, want indented @ReqCap(...)", actual)
	}
	if !strings.Contains(actual, "    adminop op1()") {
		t.Fatalf("ToFormattedString(1) = %q, want to contain %q", actual, "    adminop op1()")
	}
}

func TestPMLReqCapAndSignatureOperationSignatureToFormattedStringNoReqCap(t *testing.T) {
	signature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeAdminOp,
		"op1",
		typepkg.VOID_TYPE,
		nil,
		nil,
	)

	actual := signature.ToFormattedString(0)
	if strings.Contains(actual, "@ReqCap") {
		t.Fatalf("ToFormattedString(0) = %q, want no @ReqCap", actual)
	}
	if actual != "adminop op1() " {
		t.Fatalf("ToFormattedString(0) = %q, want %q", actual, "adminop op1() ")
	}
}

func TestPMLReqCapAndSignatureReqCapListVisitorCompilesToRequiredCapabilityFunc(t *testing.T) {
	pap := newReqCapTestPAP(t)
	executeReqCapPML(t, pap, `
set resource access rights ["read", "write"]
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create oa "oa1" in ["pc1"]
associate "ua1" to "oa1" with ["read"]
create u "u1" in ["ua1"]
create u "u2" in ["ua2"]

@ReqCap({
    require ["read"] on ["oa1"]
})
adminop test() {
    create PC "pc2"
}
`)

	op := mustGetReqCapOperation(t, pap, "test")
	if err := op.CanExecute(pap.PAP, policyctx.UserNodeByName("u1"), arg.NewArgs()); err != nil {
		t.Fatalf("CanExecute(u1) error = %v", err)
	}

	err := op.CanExecute(pap.PAP, policyctx.UserNodeByName("u2"), arg.NewArgs())
	var unauthorized *pdpunauth.UnauthorizedException
	if !errors.As(err, &unauthorized) {
		t.Fatalf("CanExecute(u2) error = %v, want UnauthorizedException", err)
	}
}

func TestPMLReqCapAndSignatureReqCapWithMultipleRequireStatements(t *testing.T) {
	pap := newReqCapTestPAP(t)
	executeReqCapPML(t, pap, `
set resource access rights ["read", "write"]
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create oa "oa1" in ["pc1"]
create oa "oa2" in ["pc1"]
associate "ua1" to "oa1" with ["read"]
associate "ua1" to "oa2" with ["write"]
create u "u1" in ["ua1"]
create u "u2" in ["ua2"]

@ReqCap({
    require ["read"] on ["oa1"]
    require ["write"] on ["oa2"]
})
adminop test() {
    create PC "pc2"
}
`)

	op := mustGetReqCapOperation(t, pap, "test")
	if err := op.CanExecute(pap.PAP, policyctx.UserNodeByName("u1"), arg.NewArgs()); err != nil {
		t.Fatalf("CanExecute(u1) error = %v", err)
	}

	err := op.CanExecute(pap.PAP, policyctx.UserNodeByName("u2"), arg.NewArgs())
	var unauthorized *pdpunauth.UnauthorizedException
	if !errors.As(err, &unauthorized) {
		t.Fatalf("CanExecute(u2) error = %v, want UnauthorizedException", err)
	}
}

func TestPMLReqCapAndSignatureAdminOpToFormattedStringWithReqCap(t *testing.T) {
	requireStmt := makeRequireStatement([]string{"read"}, []string{"oa1"})
	reqCapBlock := pmlstatement.NewPMLStatementBlock(requireStmt)
	function := pmloperation.NewPMLRequiredCapabilityFunc(reqCapBlock)
	body := pmlstatement.NewPMLStatementBlock()

	op := adminop.NewPMLStmtsAdminOperation(
		"myOp",
		typepkg.VOID_TYPE,
		nil,
		[]reqcap.RequiredCapability{function},
		body,
	)

	formatted := op.ToFormattedString(0)
	if !strings.Contains(formatted, "@ReqCap(") {
		t.Fatalf("ToFormattedString(0) = %q, want @ReqCap", formatted)
	}
	if !strings.Contains(formatted, "adminop myOp()") {
		t.Fatalf("ToFormattedString(0) = %q, want adminop myOp()", formatted)
	}
	if !strings.Contains(formatted, "require [\"read\"] on [\"oa1\"]") {
		t.Fatalf("ToFormattedString(0) = %q, want require clause", formatted)
	}
}

func makeRequireStatement(accessRights, targets []string) statementoperation.RequireStatement {
	return statementoperation.NewRequireStatement(
		newStringArrayLiteral(accessRights),
		newStringArrayLiteral(targets),
	)
}

func newStringArrayLiteral(values []string) expression.Expression {
	expressions := make([]expression.Expression, 0, len(values))
	for _, value := range values {
		expressions = append(expressions, literal.NewStringLiteralExpression(value))
	}
	return literal.NewArrayLiteralExpression(expressions, typepkg.STRING_TYPE)
}

func newReqCapTestPAP(t *testing.T) *coremempap.MemoryPAP {
	t.Helper()

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("NewMemoryPAP() error = %v", err)
	}
	return pap
}

func executeReqCapPML(t *testing.T, pap *coremempap.MemoryPAP, input string) {
	t.Helper()

	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(-1), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
}

func mustGetReqCapOperation(t *testing.T, pap *coremempap.MemoryPAP, name string) papop.Op {
	t.Helper()

	opAny, err := pap.Query().Operations().GetOperation(name)
	if err != nil {
		t.Fatalf("GetOperation(%s) error = %v", name, err)
	}
	op, ok := opAny.(papop.Op)
	if !ok {
		t.Fatalf("GetOperation(%s) type = %T, want operation.Op", name, opAny)
	}
	return op
}

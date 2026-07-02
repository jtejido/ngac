package statement_test

import (
	"errors"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	pmlexpression "github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	referenceexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
	pmladmin "github.com/jtejido/ngac/pkg/core/pap/pml/operation/admin"
	pmlroutine "github.com/jtejido/ngac/pkg/core/pap/pml/operation/routine"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	statementop "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
	"github.com/jtejido/ngac/pkg/core/util"
)

var (
	opDefNodeParam   = param.NewNodeNameFormalParameter("a").FormalParameter
	opDefStringParam = param.NewFormalParameter("b", typepkg.STRING_TYPE)
)

func TestOperationDefinitionStatementOperationFormattedString(t *testing.T) {
	stmt := statementop.NewAdminOpDefinitionStatement(
		pmladmin.NewPMLStmtsAdminOperation(
			"op1",
			typepkg.STRING_TYPE,
			[]param.FormalParameter{opDefNodeParam, opDefStringParam},
			nil,
			pmlstatement.NewPMLStatementBlock(
				statementop.NewRequireStatement(
					buildStringArrayLiteral("ar1"),
					buildExpressionArrayLiteral(referenceexpr.NewVariableReferenceExpression("a", typepkg.STRING_TYPE)),
				),
				statementop.NewRequireStatement(
					buildStringArrayLiteral("ar2"),
					buildStringArrayLiteral("node"),
				),
				basicstmt.NewReturnStatement(literalexpr.NewStringLiteralExpression("test")),
			),
		),
	)

	want0 := `adminop op1(@Node string a, string b) string {
    require ["ar1"] on [a]
    require ["ar2"] on ["node"]
    return "test"
}`
	if got := stmt.ToFormattedString(0); got != want0 {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, want0)
	}

	want1 := `    adminop op1(@Node string a, string b) string {
        require ["ar1"] on [a]
        require ["ar2"] on ["node"]
        return "test"
    }
`
	if got := stmt.ToFormattedString(1) + "\n"; got != want1 {
		t.Fatalf("ToFormattedString(1)+newline = %q, want %q", got, want1)
	}
}

func TestOperationDefinitionStatementRoutineFormattedString(t *testing.T) {
	stmt := statementop.NewRoutineDefinitionStatement(
		pmlroutine.NewPMLStmtsRoutine(
			"rou1",
			typepkg.VOID_TYPE,
			[]param.FormalParameter{opDefNodeParam, opDefStringParam},
			pmlstatement.NewPMLStatementBlock(
				statementop.NewCreatePolicyClassStatement(literalexpr.NewStringLiteralExpression("test")),
			),
		),
	)

	want0 := `routine rou1(@Node string a, string b) {
    create PC "test"
}`
	if got := stmt.ToFormattedString(0); got != want0 {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, want0)
	}

	want1 := `    routine rou1(@Node string a, string b) {
        create PC "test"
    }
`
	if got := stmt.ToFormattedString(1) + "\n"; got != want1 {
		t.Fatalf("ToFormattedString(1)+newline = %q, want %q", got, want1)
	}
}

func TestOperationDefinitionStatementToFormattedStringVoidReturn(t *testing.T) {
	stmt := statementop.NewAdminOpDefinitionStatement(
		pmladmin.NewPMLStmtsAdminOperation(
			"func1",
			typepkg.VOID_TYPE,
			[]param.FormalParameter{opDefNodeParam, opDefStringParam},
			nil,
			pmlstatement.NewPMLStatementBlock(
				statementop.NewRequireStatement(
					buildStringArrayLiteral("ar1"),
					buildExpressionArrayLiteral(referenceexpr.NewVariableReferenceExpression("a", typepkg.STRING_TYPE)),
				),
				statementop.NewRequireStatement(
					buildStringArrayLiteral("ar2"),
					buildStringArrayLiteral("node"),
				),
				basicstmt.NewReturnStatement(nil),
			),
		),
	)

	want := `adminop func1(@Node string a, string b) {
    require ["ar1"] on [a]
    require ["ar2"] on ["node"]
    return
}`
	if got := stmt.ToFormattedString(0); got != want {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, want)
	}
}

func TestOperationDefinitionStatementFormalArgOverwritesVariable(t *testing.T) {
	input := `
var a = "test"
var b = "test2"
func1(a=a, b=b)

adminop func1(string a, string b) {
    create PC a
    create PC b
}
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	requireNodeExistsByName(t, pap, "test")
	requireNodeExistsByName(t, pap, "test2")
}

func TestOperationDefinitionStatementInvokeFromDefinition(t *testing.T) {
	input := `
adminop f1(string a) {
    create PC a
}

adminop f2() {
    a := "test"
    f1(a=a)
}

f2()
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	requireNodeExistsByName(t, pap, "test")
}

func TestOperationDefinitionStatementUsingVarInOperationThrowsException(t *testing.T) {
	input := `
x := "x"

adminop func2() {
    create PC x
}
`

	pap := newStatementTestPAP(t)
	_, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input)
	var compilationErr *pmlexception.PMLCompilationException
	if !errors.As(err, &compilationErr) {
		t.Fatalf("ExecutePML() error = %v, want PMLCompilationException", err)
	}
}

func TestOperationDefinitionStatementFunctionWithRequireStmt(t *testing.T) {
	input := `
set resource access rights ["read"]
function f() {
    require ["read"] on ["oa1"]
}
create pc "pc1"
create ua "ua1" in ["pc1"]
create ua "ua2" in ["pc1"]
create oa "oa1" in ["pc1"]
create u "u1" in ["ua1", "ua2"]
associate "ua1" to "ua2" with ["*"]
associate "ua1" to "oa1" with ["*"]
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, nil, input); err != nil {
		t.Fatalf("ExecutePML(setup) error = %v", err)
	}

	engine := pdp.NewPDP(pap)
	if _, err := engine.RunTx(policyctx.UserNodeByID(util.ID("u1")), func(tx *pdp.PDPTx) (any, error) {
		return tx.ExecutePML("f()")
	}); err != nil {
		t.Fatalf("RunTx(ExecutePML(f())) error = %v", err)
	}
}

func buildExpressionArrayLiteral(values ...pmlexpression.Expression) literalexpr.ArrayLiteralExpression {
	return literalexpr.NewArrayLiteralExpression(values, typepkg.STRING_TYPE)
}

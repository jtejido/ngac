package statement_test

import (
	"testing"

	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	statementop "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestIfStatementSuccess(t *testing.T) {
	input := `
adminop func1(string s) {
    if s == "a" {
        create PC s

    } else if s == "b" {
        create PC s

    } else if s == "c" {
        create PC s

    } else {
        create PC s

    }
}

func1(s="a")
func1(s="b")
func1(s="c")
func1(s="d")
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByName("u1"), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	requireNodeExistsByName(t, pap, "a")
	requireNodeExistsByName(t, pap, "b")
	requireNodeExistsByName(t, pap, "c")
	requireNodeExistsByName(t, pap, "d")
}

func TestIfStatementToFormattedStringVoidReturn(t *testing.T) {
	stmt := basicstmt.NewIfStatement(
		basicstmt.NewConditionalBlock(
			literalexpr.NewBoolLiteralExpression(true),
			pmlstatement.NewPMLStatementBlock(
				statementop.NewCreatePolicyClassStatement(literalexpr.NewStringLiteralExpression("a")),
			),
		),
		[]basicstmt.ConditionalBlock{
			basicstmt.NewConditionalBlock(
				literalexpr.NewBoolLiteralExpression(true),
				pmlstatement.NewPMLStatementBlock(
					statementop.NewCreatePolicyClassStatement(literalexpr.NewStringLiteralExpression("b")),
				),
			),
			basicstmt.NewConditionalBlock(
				literalexpr.NewBoolLiteralExpression(true),
				pmlstatement.NewPMLStatementBlock(
					statementop.NewCreatePolicyClassStatement(literalexpr.NewStringLiteralExpression("c")),
				),
			),
		},
		pmlstatement.NewPMLStatementBlock(
			statementop.NewCreatePolicyClassStatement(literalexpr.NewStringLiteralExpression("d")),
		),
	)

	want0 := `if true {
    create PC "a"
} else if true {
    create PC "b"
} else if true {
    create PC "c"
} else {
    create PC "d"
}`
	if got := stmt.ToFormattedString(0); got != want0 {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, want0)
	}

	want1 := `    if true {
        create PC "a"
    } else if true {
        create PC "b"
    } else if true {
        create PC "c"
    } else {
        create PC "d"
    }
`
	if got := stmt.ToFormattedString(1) + "\n"; got != want1 {
		t.Fatalf("ToFormattedString(1)+newline = %q, want %q", got, want1)
	}
}

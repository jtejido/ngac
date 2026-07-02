package statement_test

import (
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	referenceexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	basicstmt "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	statementop "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestForeachStatementSuccess(t *testing.T) {
	stmt := basicstmt.NewForeachStatement(
		"x",
		"",
		buildStringArrayLiteral("a", "b", "c"),
		[]pmlstatement.PMLStatement{
			statementop.NewCreatePolicyClassStatement(referenceexpr.NewVariableReferenceExpression("x", typepkg.STRING_TYPE)),
		},
	)

	pap := newForeachTestPAP(t)
	userContext := policyctx.UserNodeByName("u1")
	executionContext, err := pmlcontext.NewExecutionContext(userContext, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	if _, err := stmt.Execute(executionContext, pap.PAP); err != nil {
		t.Fatalf("array foreach Execute() error = %v", err)
	}

	policyClasses, err := pap.Query().Graph().GetPolicyClasses()
	if err != nil {
		t.Fatalf("GetPolicyClasses() error = %v", err)
	}
	if len(policyClasses) != 5 {
		t.Fatalf("len(GetPolicyClasses()) after array foreach = %d, want 5", len(policyClasses))
	}
	requirePolicyClassIDs(t, policyClasses, util.ID("a"), util.ID("b"), util.ID("c"))

	stmt = basicstmt.NewForeachStatement(
		"x",
		"y",
		buildStringMapLiteral("a", "b", "c", "d"),
		[]pmlstatement.PMLStatement{
			statementop.NewCreatePolicyClassStatement(referenceexpr.NewVariableReferenceExpression("x", typepkg.STRING_TYPE)),
			statementop.NewCreatePolicyClassStatement(referenceexpr.NewVariableReferenceExpression("y", typepkg.STRING_TYPE)),
		},
	)

	pap = newForeachTestPAP(t)
	executionContext, err = pmlcontext.NewExecutionContext(userContext, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	if _, err := stmt.Execute(executionContext, pap.PAP); err != nil {
		t.Fatalf("map key/value foreach Execute() error = %v", err)
	}

	policyClasses, err = pap.Query().Graph().GetPolicyClasses()
	if err != nil {
		t.Fatalf("GetPolicyClasses() error = %v", err)
	}
	if len(policyClasses) != 6 {
		t.Fatalf("len(GetPolicyClasses()) after map key/value foreach = %d, want 6", len(policyClasses))
	}
	requirePolicyClassIDs(t, policyClasses, util.ID("a"), util.ID("b"), util.ID("c"), util.ID("d"))

	stmt = basicstmt.NewForeachStatement(
		"x",
		"",
		buildStringMapLiteral("a", "b", "c", "d"),
		[]pmlstatement.PMLStatement{
			statementop.NewCreatePolicyClassStatement(referenceexpr.NewVariableReferenceExpression("x", typepkg.STRING_TYPE)),
		},
	)

	pap = newForeachTestPAP(t)
	executionContext, err = pmlcontext.NewExecutionContext(userContext, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	if _, err := stmt.Execute(executionContext, pap.PAP); err != nil {
		t.Fatalf("map key-only foreach Execute() error = %v", err)
	}

	policyClasses, err = pap.Query().Graph().GetPolicyClasses()
	if err != nil {
		t.Fatalf("GetPolicyClasses() error = %v", err)
	}
	if len(policyClasses) != 4 {
		t.Fatalf("len(GetPolicyClasses()) after map key-only foreach = %d, want 4", len(policyClasses))
	}
	requirePolicyClassIDs(t, policyClasses, util.ID("a"), util.ID("c"))
}

func TestForeachStatementOverwriteValues(t *testing.T) {
	stmt := basicstmt.NewForeachStatement(
		"x",
		"",
		buildStringArrayLiteral("a", "b", "c"),
		[]pmlstatement.PMLStatement{
			basicstmt.NewVariableAssignmentStatement("test", false, referenceexpr.NewVariableReferenceExpression("x", typepkg.STRING_TYPE)),
		},
	)

	pap := newForeachTestPAP(t)
	userContext := policyctx.UserNodeByName("u1")
	executionContext, err := pmlcontext.NewExecutionContext(userContext, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	if err := executionContext.Scope().AddVariable("test", "test"); err != nil {
		t.Fatalf("AddVariable(test) error = %v", err)
	}
	if _, err := stmt.Execute(executionContext, pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	got, err := executionContext.Scope().GetVariable("test")
	if err != nil {
		t.Fatalf("GetVariable(test) error = %v", err)
	}
	if got != "c" {
		t.Fatalf("GetVariable(test) = %#v, want %q", got, "c")
	}
}

func TestForeachStatementArrayToFormattedString(t *testing.T) {
	stmt := basicstmt.NewForeachStatement(
		"x",
		"",
		buildStringArrayLiteral("a", "b", "c"),
		[]pmlstatement.PMLStatement{
			statementop.NewCreatePolicyClassStatement(referenceexpr.NewVariableReferenceExpression("x", typepkg.STRING_TYPE)),
		},
	)

	want0 := `foreach x in ["a", "b", "c"] {
    create PC x
}`
	if got := stmt.ToFormattedString(0); got != want0 {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, want0)
	}

	want1 := `    foreach x in ["a", "b", "c"] {
        create PC x
    }
`
	if got := stmt.ToFormattedString(1) + "\n"; got != want1 {
		t.Fatalf("ToFormattedString(1)+newline = %q, want %q", got, want1)
	}
}

func TestForeachStatementMapToFormattedString(t *testing.T) {
	stmt := basicstmt.NewForeachStatement(
		"x",
		"y",
		buildStringMapLiteral("a", "b", "c", "d"),
		[]pmlstatement.PMLStatement{
			statementop.NewCreatePolicyClassStatement(referenceexpr.NewVariableReferenceExpression("x", typepkg.STRING_TYPE)),
		},
	)

	want0 := `foreach x, y in {"a": "b", "c": "d"} {
    create PC x
}`
	if got := stmt.ToFormattedString(0); got != want0 {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, want0)
	}

	want1 := `    foreach x, y in {"a": "b", "c": "d"} {
        create PC x
    }
`
	if got := stmt.ToFormattedString(1) + "\n"; got != want1 {
		t.Fatalf("ToFormattedString(1)+newline = %q, want %q", got, want1)
	}
}

func TestForeachStatementReturnEndsExecution(t *testing.T) {
	input := `
f1()

adminop f1() {
    foreach x in ["1", "2", "3"] {
        if x == "2" {
            return
        }

        create PC x
    }
}
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML(array return) error = %v", err)
	}
	requireNodeExistsByName(t, pap, "1")
	requireNodeMissingByName(t, pap, "2")

	input = `
f1()

adminop f1() {
    foreach x, y in {"1": "1", "2": "2"} {
        if x == "2" {
            return
        }

        create PC x
    }
}
`

	pap = newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML(map return) error = %v", err)
	}
	requireNodeExistsByName(t, pap, "1")
	requireNodeMissingByName(t, pap, "2")
}

func newForeachTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()

	pap := newStatementTestPAP(t)
	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1}); err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	return pap
}

func buildStringArrayLiteral(values ...string) literalexpr.ArrayLiteralExpression {
	expressions := make([]expression.Expression, 0, len(values))
	for _, value := range values {
		expressions = append(expressions, literalexpr.NewStringLiteralExpression(value))
	}
	return literalexpr.NewArrayLiteralExpression(expressions, typepkg.STRING_TYPE)
}

func buildStringMapLiteral(values ...string) literalexpr.MapLiteralExpression {
	entries := make([]literalexpr.MapLiteralEntry, 0, len(values)/2)
	for i := 0; i < len(values); i += 2 {
		entries = append(entries, literalexpr.NewMapLiteralEntry(
			literalexpr.NewStringLiteralExpression(values[i]),
			literalexpr.NewStringLiteralExpression(values[i+1]),
		))
	}
	return literalexpr.NewMapLiteralExpressionFromEntries(entries, typepkg.STRING_TYPE, typepkg.STRING_TYPE)
}

func requirePolicyClassIDs(t *testing.T, actual []int64, want ...int64) {
	t.Helper()

	actualSet := map[int64]struct{}{}
	for _, id := range actual {
		actualSet[id] = struct{}{}
	}
	for _, id := range want {
		if _, ok := actualSet[id]; !ok {
			t.Fatalf("policy classes = %v, want to contain %d", actual, id)
		}
	}
}

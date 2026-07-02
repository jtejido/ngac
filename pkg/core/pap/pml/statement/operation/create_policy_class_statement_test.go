package operation

import (
	"testing"

	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func newOperationTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()

	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func newExecutionContext(t *testing.T, pap *util.TestPAP, authorName string) *pmlcontext.ExecutionContext {
	t.Helper()

	ctx, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByName(authorName), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	return ctx
}

func stringLiteral(value string) expression.Expression {
	return literalexpr.NewStringLiteralExpression(value)
}

func stringArrayLiteral(values ...string) expression.Expression {
	items := make([]expression.Expression, 0, len(values))
	for _, value := range values {
		items = append(items, literalexpr.NewStringLiteralExpression(value))
	}
	return literalexpr.NewArrayLiteralExpression(items, typepkg.STRING_TYPE)
}

func stringMapLiteral(entries ...string) expression.Expression {
	compiled := map[expression.Expression]expression.Expression{}
	for i := 0; i < len(entries); i += 2 {
		compiled[literalexpr.NewStringLiteralExpression(entries[i])] = literalexpr.NewStringLiteralExpression(entries[i+1])
	}
	return literalexpr.NewMapLiteralExpression(compiled, typepkg.STRING_TYPE, typepkg.STRING_TYPE)
}

func mustNodeID(t *testing.T, pap *util.TestPAP, name string) int64 {
	t.Helper()

	node, err := pap.Query().Graph().GetNodeByName(name)
	if err != nil {
		t.Fatalf("GetNodeByName(%q) error = %v", name, err)
	}
	return node.GetID()
}

func requireNodeExists(t *testing.T, pap *util.TestPAP, name string, want bool) {
	t.Helper()

	got, err := pap.Query().Graph().NodeExistsByName(name)
	if err != nil {
		t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
	}
	if got != want {
		t.Fatalf("NodeExistsByName(%q) = %v, want %v", name, got, want)
	}
}

func requireAdjacentDescendantsContain(t *testing.T, pap *util.TestPAP, name string, want ...string) {
	t.Helper()

	descendants, err := pap.Query().Graph().GetAdjacentDescendants(mustNodeID(t, pap, name))
	if err != nil {
		t.Fatalf("GetAdjacentDescendants(%q) error = %v", name, err)
	}
	got := map[int64]struct{}{}
	for _, id := range descendants {
		got[id] = struct{}{}
	}
	for _, target := range want {
		id := mustNodeID(t, pap, target)
		if _, ok := got[id]; !ok {
			t.Fatalf("adjacent descendants of %q missing %q", name, target)
		}
	}
}

func requireAssociation(t *testing.T, pap *util.TestPAP, sourceName, targetName string, ars ...string) {
	t.Helper()

	associations, err := pap.Query().Graph().GetAssociationsWithSource(mustNodeID(t, pap, sourceName))
	if err != nil {
		t.Fatalf("GetAssociationsWithSource(%q) error = %v", sourceName, err)
	}
	targetID := mustNodeID(t, pap, targetName)
	wantARs := accessright.New(ars...)
	for _, association := range associations {
		if association.Target() == targetID && equalAccessRightSets(association.AccessRightSet(), wantARs) {
			return
		}
	}
	t.Fatalf("association %q -> %q with %v not found", sourceName, targetName, wantARs)
}

func requireNoAssociation(t *testing.T, pap *util.TestPAP, sourceName, targetName string) {
	t.Helper()

	associations, err := pap.Query().Graph().GetAssociationsWithSource(mustNodeID(t, pap, sourceName))
	if err != nil {
		t.Fatalf("GetAssociationsWithSource(%q) error = %v", sourceName, err)
	}
	targetID := mustNodeID(t, pap, targetName)
	for _, association := range associations {
		if association.Target() == targetID {
			t.Fatalf("unexpected association %q -> %q", sourceName, targetName)
		}
	}
}

func newTestOperation(name string) coreop.Function {
	return coreop.Function{
		Operation: coreop.NewOperation(name, typepkg.VOID_TYPE, nil, nil),
	}
}

func equalAccessRightSets(a, b accessright.AccessRightSet) bool {
	if len(a) != len(b) {
		return false
	}
	for item := range a {
		if _, ok := b[item]; !ok {
			return false
		}
	}
	return true
}

func TestCreatePolicyClassStatement(t *testing.T) {
	stmt := NewCreatePolicyClassStatement(stringLiteral("pc1"))

	pap := newOperationTestPAP(t)
	if _, err := pap.Modify().Graph().CreatePolicyClass("pc2"); err != nil {
		t.Fatalf("CreatePolicyClass(pc2) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{mustNodeID(t, pap, "pc2")}); err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUser("u2", []int64{mustNodeID(t, pap, "ua2")}); err != nil {
		t.Fatalf("CreateUser(u2) error = %v", err)
	}

	if _, err := stmt.Execute(newExecutionContext(t, pap, "u2"), pap.PAP); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	requireNodeExists(t, pap, "pc1", true)
	if got := stmt.ToFormattedString(0); got != `create PC "pc1"` {
		t.Fatalf("ToFormattedString(0) = %q, want %q", got, `create PC "pc1"`)
	}
	if got := stmt.ToFormattedString(1); got != `    create PC "pc1"` {
		t.Fatalf("ToFormattedString(1) = %q, want %q", got, `    create PC "pc1"`)
	}
}

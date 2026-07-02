package visitor

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	obeventop "github.com/jtejido/ngac/pkg/core/pap/obligation/event/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlscope "github.com/jtejido/ngac/pkg/core/pap/pml/scope"
)

func buildScopeWithTestOp(t *testing.T) *pmlcontext.VisitorContext {
	t.Helper()

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	compileScope, err := pmlscope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	argA := param.NewFormalParameter("argA", typepkg.STRING_TYPE)
	sig := pmloperation.NewPMLOperationSignatureWithEvents(
		pmloperation.OperationTypeResourceOp,
		"testOp",
		typepkg.VOID_TYPE,
		[]param.FormalParameter{argA},
		[]param.FormalParameter{argA},
		nil,
	)
	if err := compileScope.AddOperation("testOp", sig); err != nil {
		t.Fatalf("AddOperation(testOp) error = %v", err)
	}
	return pmlcontext.NewVisitorContext(compileScope)
}

func TestCreateObligationStmtVisitor(t *testing.T) {
	t.Run("Success", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create obligation "test"
when any user
performs any operation
do(ctx) {}`)
		visitorCtx := newVisitorContext(t)
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateObligationStatement() error = %v", err)
		}
		want := "create obligation \"test\"\nwhen any user\nperforms any operation\ndo (ctx) {\n}"
		if got := stmt.ToFormattedString(0); got != want {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, want)
		}
	})

	t.Run("VariableInProcess", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create obligation "o1"
when process test
performs any operation
do(ctx) {}`)
		visitorCtx := newVisitorContext(t)
		visitorCtx.Scope().AddVariable("test", compiler.NewVariable("test", typepkg.STRING_TYPE, false))
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateObligationStatement() error = %v", err)
		}
		want := "create obligation \"o1\"\nwhen process test\nperforms any operation\ndo (ctx) {\n}"
		if got := stmt.ToFormattedString(0); got != want {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, want)
		}
	})

	t.Run("UsernameInNegateLogicalAndParenPatterns", func(t *testing.T) {
		cases := []struct {
			name  string
			input string
			want  string
		}{
			{
				name: "Username",
				input: `
create obligation "o1"
when user "alice"
performs any operation
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen user \"alice\"\nperforms any operation\ndo (ctx) {\n}",
			},
			{
				name: "In",
				input: `
create obligation "o1"
when user in "ua1"
performs any operation
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen user in \"ua1\"\nperforms any operation\ndo (ctx) {\n}",
			},
			{
				name: "Negate",
				input: `
create obligation "o1"
when !user "alice"
performs any operation
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen !user \"alice\"\nperforms any operation\ndo (ctx) {\n}",
			},
			{
				name: "LogicalAnd",
				input: `
create obligation "o1"
when user "alice" && user in "ua1"
performs any operation
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen user \"alice\" && user in \"ua1\"\nperforms any operation\ndo (ctx) {\n}",
			},
			{
				name: "LogicalOr",
				input: `
create obligation "o1"
when user "alice" || user in "ua1"
performs any operation
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen user \"alice\" || user in \"ua1\"\nperforms any operation\ndo (ctx) {\n}",
			},
			{
				name: "Paren",
				input: `
create obligation "o1"
when (user "alice")
performs any operation
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen (user \"alice\")\nperforms any operation\ndo (ctx) {\n}",
			},
			{
				name: "ProcessLiteral",
				input: `
create obligation "o1"
when process "p1"
performs any operation
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen process \"p1\"\nperforms any operation\ndo (ctx) {\n}",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				stmtCtx := parseStatement(t, tc.input)
				visitorCtx := newVisitorContext(t)
				adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
				stmt, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
				if err != nil {
					t.Fatalf("VisitCreateObligationStatement() error = %v", err)
				}
				if got := stmt.ToFormattedString(0); got != tc.want {
					t.Fatalf("ToFormattedString(0) = %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("MatchesOperationNoOnClause", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create obligation "o1"
when any user
performs "assign"
do(ctx) {}`)
		visitorCtx := newVisitorContext(t)
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateObligationStatement() error = %v", err)
		}
		if got := stmt.EventPattern().OperationPattern.(obeventop.MatchesOperationPattern).OpName(); got != "assign" {
			t.Fatalf("OpName() = %q, want %q", got, "assign")
		}
	})

	t.Run("MatchesOperationOnClause", func(t *testing.T) {
		cases := []struct {
			name  string
			input string
			want  string
		}{
			{
				name: "EmptyArgs",
				input: `
create obligation "o1"
when any user
performs "testOp" on() { return true }
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen any user\nperforms \"testOp\" on () {\n    return true\n}\ndo (ctx) {\n}",
			},
			{
				name: "NamedArgs",
				input: `
create obligation "o1"
when any user
performs "testOp" on(argA) { return true }
do(ctx) {}`,
				want: "create obligation \"o1\"\nwhen any user\nperforms \"testOp\" on (argA) {\n    return true\n}\ndo (ctx) {\n}",
			},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				stmtCtx := parseStatement(t, tc.input)
				visitorCtx := buildScopeWithTestOp(t)
				adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
				stmt, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
				if err != nil {
					t.Fatalf("VisitCreateObligationStatement() error = %v", err)
				}
				if got := stmt.ToFormattedString(0); got != tc.want {
					t.Fatalf("ToFormattedString(0) = %q, want %q", got, tc.want)
				}
			})
		}
	})

	t.Run("UnknownOperation", func(t *testing.T) {
		assertCompilationError(t, `
create obligation "o1"
when any user
performs "unknownOp" on() { return true }
do(ctx) {}`, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
			adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
			_, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
			return err
		}, "unknown operation 'unknownOp' in scope")
	})

	t.Run("InvalidArgName", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create obligation "o1"
when any user
performs "testOp" on(badArg) { return true }
do(ctx) {}`)
		visitorCtx := buildScopeWithTestOp(t)
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		_, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
		if err == nil {
			t.Fatal("VisitCreateObligationStatement() error = nil, want invalid arg name error")
		}
		if err.Error() != "expected arg names [argA] but found [badArg]" {
			t.Fatalf("error = %v, want %q", err, "expected arg names [argA] but found [badArg]")
		}
	})

	t.Run("ResponseWithStatements", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create obligation "o1"
when any user
performs any operation
do(ctx) {
    create PC "pc1"
}`)
		visitorCtx := newVisitorContext(t)
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateObligationStatement() error = %v", err)
		}
		want := "create obligation \"o1\"\nwhen any user\nperforms any operation\ndo (ctx) {\n    create PC \"pc1\"\n}"
		if got := stmt.ToFormattedString(0); got != want {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, want)
		}
	})

	t.Run("ResponseEventCtxVariableUsage", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create obligation "o1"
when any user
performs any operation
do(evtCtx) {
    create PC evtCtx.opName
}`)
		visitorCtx := newVisitorContext(t)
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateObligationStatement() error = %v", err)
		}
		if stmt.Response().EventContextVariable != "evtCtx" {
			t.Fatalf("EventContextVariable = %q, want %q", stmt.Response().EventContextVariable, "evtCtx")
		}
		if len(stmt.Response().Statements) != 1 {
			t.Fatalf("len(Response().Statements) = %d, want 1", len(stmt.Response().Statements))
		}
	})

	t.Run("NameVariableExpression", func(t *testing.T) {
		stmtCtx := parseStatement(t, `
create obligation obligName
when any user
performs any operation
do(ctx) {}`)
		visitorCtx := newVisitorContext(t)
		visitorCtx.Scope().AddVariable("obligName", compiler.NewVariable("obligName", typepkg.STRING_TYPE, false))
		adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
		stmt, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
		if err != nil {
			t.Fatalf("VisitCreateObligationStatement() error = %v", err)
		}
		want := "create obligation obligName\nwhen any user\nperforms any operation\ndo (ctx) {\n}"
		if got := stmt.ToFormattedString(0); got != want {
			t.Fatalf("ToFormattedString(0) = %q, want %q", got, want)
		}
	})

	t.Run("InvalidExpressions", func(t *testing.T) {
		cases := []struct {
			name  string
			input string
			want  string
		}{
			{"InvalidName", `create obligation ["test"] when any user performs any operation do(ctx) {}`, "expected expression type string, got []string"},
			{"InvalidUsername", `create obligation "o1" when user ["alice"] performs any operation do(ctx) {}`, "expected expression type string, got []string"},
			{"InvalidIn", `create obligation "o1" when user in ["ua1"] performs any operation do(ctx) {}`, "expected expression type string, got []string"},
			{"InvalidProcess", `create obligation "o1" when process ["p1"] performs any operation do(ctx) {}`, "expected expression type string, got []string"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				assertCompilationError(t, tc.input, func(visitorCtx *pmlcontext.VisitorContext, stmtCtx *pmlantlr.StatementContext) error {
					adminCtx := stmtCtx.AdminOperationStatement().(*pmlantlr.AdminOperationStatementContext)
					_, err := NewCreateObligationStmtVisitor(visitorCtx).VisitCreateObligationStatement(adminCtx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
					return err
				}, tc.want)
			})
		}
	})
}

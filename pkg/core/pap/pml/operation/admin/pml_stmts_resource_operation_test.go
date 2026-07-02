package admin_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
	papquery "github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestPMLStmtsResourceOperation(t *testing.T) {
	t.Run("NonPMLResourceOpInvokedInPML", func(t *testing.T) {
		pap, err := coremempap.New()
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
			t.Fatalf("SetResourceAccessRights() error = %v", err)
		}

		op := coreop.ResourceOperation{Operation: coreop.NewOperation("op1", typepkg.STRING_TYPE, nil, nil)}
		op.WithExecutor(func(_ papquery.PolicyQuery, _ policyctx.UserContext, _ arg.Args) (any, error) {
			return "test", nil
		})
		if err := pap.Modify().Operations().CreateOperation(op); err != nil {
			t.Fatalf("CreateOperation(op1) error = %v", err)
		}

		executePMLStatements(t, pap, policyctx.UserNodeByName("u1"), `
t := op1()
create pc t
`)

		exists, err := pap.Query().Graph().NodeExistsByName("test")
		if err != nil {
			t.Fatalf("NodeExistsByName(test) error = %v", err)
		}
		if !exists {
			t.Fatal("expected node test to exist")
		}
	})

	t.Run("PMLResourceOpInvokedInPML", func(t *testing.T) {
		pap, err := coremempap.New()
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		executePMLStatements(t, pap, policyctx.UserNodeByName("u1"), `
set resource access rights ["read"]

resourceop op1() string {
    return "test"
}

t := op1()
create pc t
`)

		exists, err := pap.Query().Graph().NodeExistsByName("test")
		if err != nil {
			t.Fatalf("NodeExistsByName(test) error = %v", err)
		}
		if !exists {
			t.Fatal("expected node test to exist")
		}
	})

	t.Run("PMLResourceOpCanOnlyCallQueryOrFunctions", func(t *testing.T) {
		pap, err := coremempap.New()
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		actual := executePMLStatements(t, pap, policyctx.UserNodeByName("u1"), `
set resource access rights ["read"]

create pc "a"
create pc "b"

resourceop op1([]string a) map[string]any {
    if contains(arr=a, element="a") {
        return get_node(node_name="a")
    }

    return {}
}

return op1(a=["a", "b"])
`)

		actualMap, ok := actual.(map[any]any)
		if !ok {
			t.Fatalf("actual type = %T, want map[any]any", actual)
		}
		if got := actualMap["name"]; got != "a" {
			t.Fatalf("actual[\"name\"] = %#v, want %q", got, "a")
		}
		if got := actualMap["type"]; got != "PC" {
			t.Fatalf("actual[\"type\"] = %#v, want %q", got, "PC")
		}
		properties, ok := actualMap["properties"].(map[string]string)
		if !ok {
			t.Fatalf("actual[\"properties\"] type = %T, want map[string]string", actualMap["properties"])
		}
		if len(properties) != 0 {
			t.Fatalf("actual[\"properties\"] = %#v, want empty map", properties)
		}
	})
}

func executePMLStatements(t *testing.T, pap *coremempap.MemoryPAP, author policyctx.UserContext, input string) any {
	t.Helper()

	compiled, err := pml.NewPMLCompiler().CompilePML(pap.PAP, input)
	if err != nil {
		t.Fatalf("CompilePML() error = %v", err)
	}

	execCtx, err := pmlcontext.NewExecutionContext(author, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}

	stmtResult, err := execCtx.ExecuteStatements(compiled, arg.NewArgs())
	if err != nil {
		t.Fatalf("ExecuteStatements() error = %v", err)
	}

	if ret, ok := stmtResult.(result.ReturnResult); ok {
		return ret.Value()
	}
	return nil
}

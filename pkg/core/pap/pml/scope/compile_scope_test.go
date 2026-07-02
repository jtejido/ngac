package scope_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlbasic "github.com/jtejido/ngac/pkg/core/pap/pml/operation/basic"
	pmlquery "github.com/jtejido/ngac/pkg/core/pap/pml/operation/query"
	"github.com/jtejido/ngac/pkg/core/pap/pml/scope"
)

func TestCompileAndExecuteScopeLoadBuiltinsAndClassifyPMLWrappers(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	functionOp := pmlbasic.NewPMLFunctionOperation("test_function", typepkg.STRING_TYPE, nil)
	queryOp := pmlquery.NewPMLQueryOperation("test_query", typepkg.STRING_TYPE, nil, nil)
	if err := pap.Modify().Operations().CreateOperation(functionOp); err != nil {
		t.Fatalf("CreateOperation(test_function) error = %v", err)
	}
	if err := pap.Modify().Operations().CreateOperation(queryOp); err != nil {
		t.Fatalf("CreateOperation(test_query) error = %v", err)
	}

	compileScope, err := scope.NewCompileScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewCompileScope() error = %v", err)
	}
	if _, err := compileScope.GetOperation("contains"); err != nil {
		t.Fatalf("GetOperation(contains) error = %v", err)
	}
	if _, err := compileScope.GetOperation("get_node"); err != nil {
		t.Fatalf("GetOperation(get_node) error = %v", err)
	}

	functionSig, err := compileScope.GetOperation("test_function")
	if err != nil {
		t.Fatalf("GetOperation(test_function) error = %v", err)
	}
	if functionSig.Type() != pmloperation.OperationTypeFunction {
		t.Fatalf("test_function type = %v, want function", functionSig.Type())
	}

	querySig, err := compileScope.GetOperation("test_query")
	if err != nil {
		t.Fatalf("GetOperation(test_query) error = %v", err)
	}
	if querySig.Type() != pmloperation.OperationTypeQuery {
		t.Fatalf("test_query type = %v, want query", querySig.Type())
	}

	execScope, err := scope.NewExecuteScope(pap.PAP)
	if err != nil {
		t.Fatalf("NewExecuteScope() error = %v", err)
	}
	if _, err := execScope.GetOperation("contains"); err != nil {
		t.Fatalf("GetOperation(contains) error = %v", err)
	}
	if _, err := execScope.GetOperation("get_node"); err != nil {
		t.Fatalf("GetOperation(get_node) error = %v", err)
	}

	functionsOnly := execScope.CopyFunctionsOnly()
	if !functionsOnly.OperationExists("contains") {
		t.Fatal("CopyFunctionsOnly() missing builtin function contains")
	}
	if !functionsOnly.OperationExists("test_function") {
		t.Fatal("CopyFunctionsOnly() missing PML function test_function")
	}
	if functionsOnly.OperationExists("get_node") {
		t.Fatal("CopyFunctionsOnly() unexpectedly contains builtin query get_node")
	}
	if functionsOnly.OperationExists("test_query") {
		t.Fatal("CopyFunctionsOnly() unexpectedly contains PML query test_query")
	}

	functionsAndQueries := execScope.CopyFunctionsAndQueriesOnly()
	if !functionsAndQueries.OperationExists("contains") {
		t.Fatal("CopyFunctionsAndQueriesOnly() missing builtin function contains")
	}
	if !functionsAndQueries.OperationExists("get_node") {
		t.Fatal("CopyFunctionsAndQueriesOnly() missing builtin query get_node")
	}
	if !functionsAndQueries.OperationExists("test_function") {
		t.Fatal("CopyFunctionsAndQueriesOnly() missing PML function test_function")
	}
	if !functionsAndQueries.OperationExists("test_query") {
		t.Fatal("CopyFunctionsAndQueriesOnly() missing PML query test_query")
	}
}

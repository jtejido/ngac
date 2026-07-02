package operation_test

import (
	"errors"
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestPMLOperationOperationsPersisted(t *testing.T) {
	pmlInput := `
function test() string {
    return "test"
}
`

	memoryPAP, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if _, err := pml.Execute(memoryPAP.PAP, policyctx.UserNodeByID(0), pmlInput); err != nil {
		t.Fatalf("Execute(function test) error = %v", err)
	}

	operationNames, err := memoryPAP.Query().Operations().GetOperationNames()
	if err != nil {
		t.Fatalf("GetOperationNames() error = %v", err)
	}
	if !containsString(operationNames, "test") {
		t.Fatalf("GetOperationNames() = %v, want to contain %q", operationNames, "test")
	}

	pmlInput = `
create PC test()
`
	if _, err := pml.Execute(memoryPAP.PAP, policyctx.UserNodeByID(0), pmlInput); err != nil {
		t.Fatalf("Execute(create PC test()) error = %v", err)
	}

	exists, err := memoryPAP.Query().Graph().NodeExistsByName("test")
	if err != nil {
		t.Fatalf("NodeExistsByName(test) error = %v", err)
	}
	if !exists {
		t.Fatal("NodeExistsByName(test) = false, want true")
	}
}

func TestPMLOperationFunctionsCannotCallOperationsOrRoutines(t *testing.T) {
	pmlInput := `
adminop op1(string s) {
    create pc s
}

function test() {
   op1(d="test")
}
`

	memoryPAP, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = pml.Execute(memoryPAP.PAP, policyctx.UserNodeByID(0), pmlInput)
	var compilationErr *pmlexception.PMLCompilationException
	if !errors.As(err, &compilationErr) {
		t.Fatalf("Execute(adminop in function) error = %v, want PMLCompilationException", err)
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "unknown operation 'op1' in scope" {
		t.Fatalf("first error message = %q, want %q", got, "unknown operation 'op1' in scope")
	}

	pmlInput2 := `
routine rou1(string s) {
    create pc s
}

function test() {
   rou1(a="test")
}
`

	memoryPAP2, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	_, err = pml.Execute(memoryPAP2.PAP, policyctx.UserNodeByID(0), pmlInput2)
	if !errors.As(err, &compilationErr) {
		t.Fatalf("Execute(routine in function) error = %v, want PMLCompilationException", err)
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "unknown operation 'rou1' in scope" {
		t.Fatalf("first error message = %q, want %q", got, "unknown operation 'rou1' in scope")
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

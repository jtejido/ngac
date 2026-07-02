package statement_test

import (
	"testing"

	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestReturnStatementReturnValueIsUnwrapped(t *testing.T) {
	input := `
adminop f1() string {
    return f2()
}

adminop f2() string {
    return "test"
}

create PC f1()
`

	pap := newStatementTestPAP(t)
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByID(0), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
}

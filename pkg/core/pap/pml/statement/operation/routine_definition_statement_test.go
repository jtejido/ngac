package operation_test

import (
	"fmt"
	"testing"

	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestRoutineDefinitionStatementSuccess(t *testing.T) {
	input := `routine routine1(string a) {
    create PC a
    create OA "oa1" in [a]
}`

	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	if _, err := pml.Execute(pap.PAP, policyctx.UserNodeByName("u1"), input); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}

	opAny, err := pap.Query().Operations().GetOperation("routine1")
	if err != nil {
		t.Fatalf("GetOperation(routine1) error = %v", err)
	}
	stringer, ok := opAny.(fmt.Stringer)
	if !ok {
		t.Fatalf("GetOperation(routine1) type = %T, want fmt.Stringer", opAny)
	}
	if got := stringer.String(); got != input {
		t.Fatalf("String() = %q, want %q", got, input)
	}
}

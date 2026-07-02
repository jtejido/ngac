package operation_test

import (
	"testing"

	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestReqCapVisitorCallFunctionInReqCap(t *testing.T) {
	input := `
@ReqCap({
    if true {
        require ["admin:graph:assignment:ascendant:create"] on [PM_ADMIN_BASE_OA]
    }
})
adminop op1() {

}

create pc "pc1"
create ua "ua1" in ["pc1"]
create u "u1" in ["ua1"]
associate "ua1" to PM_ADMIN_BASE_OA with ["*"]
`

	testPAP, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}

	if _, err := pml.Execute(testPAP.PAP, nil, input); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	opAny, err := testPAP.Query().Operations().GetOperation("op1")
	if err != nil {
		t.Fatalf("GetOperation(op1) error = %v", err)
	}
	op, ok := opAny.(coreop.Op)
	if !ok {
		t.Fatalf("operation type = %T, want operation.Op", opAny)
	}
	if err := op.CanExecute(testPAP.PAP, policyctx.UserNodeByID(util.ID("u1")), arg.NewArgs()); err != nil {
		t.Fatalf("CanExecute() error = %v", err)
	}
}

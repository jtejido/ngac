package admin_test

import (
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
)

func TestPMLAdminOperationSignatureToFormattedString(t *testing.T) {
	signature := pmloperation.NewPMLOperationSignature(
		pmloperation.OperationTypeAdminOp,
		"op1",
		typepkg.ListOf(typepkg.STRING_TYPE),
		[]param.FormalParameter{
			param.NewNodeNameFormalParameter("a").FormalParameter,
			param.NewFormalParameter("b", typepkg.STRING_TYPE),
			param.NewFormalParameter("c", typepkg.STRING_TYPE),
		},
		nil,
	)

	actual := signature.ToFormattedString(0)
	want := "adminop op1(@Node string a, string b, string c) []string "
	if actual != want {
		t.Fatalf("ToFormattedString(0) = %q, want %q", actual, want)
	}
}

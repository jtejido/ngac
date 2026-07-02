package builtin_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	builtinpkg "github.com/jtejido/ngac/pkg/core/pap/pml/operation/builtin"
)

func TestGetAssociationsWithTargetOk(t *testing.T) {
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	graph := pap.Modify().Graph()
	pc1, err := graph.CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	ua1, err := graph.CreateUserAttribute("ua1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	oa1, err := graph.CreateObjectAttribute("oa1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
	}
	if err := graph.Associate(ua1, oa1, accessright.New("*")); err != nil {
		t.Fatalf("Associate(ua1, oa1) error = %v", err)
	}

	op := builtinpkg.NewGetAssociationsWithTarget()
	args, err := argsForSingleBuiltinNodeName(op, "oa1")
	if err != nil {
		t.Fatalf("argsForSingleBuiltinNodeName(oa1) error = %v", err)
	}

	actual, err := op.Execute(pap.PAP, nil, args)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	result, ok := actual.([]any)
	if !ok {
		t.Fatalf("Execute() type = %T, want []any", actual)
	}
	if len(result) != 1 {
		t.Fatalf("len(result) = %d, want 1", len(result))
	}

	first, ok := result[0].(map[string]any)
	if !ok {
		t.Fatalf("result[0] type = %T, want map[string]any", result[0])
	}
	want := map[string]any{"ua": "ua1", "target": "oa1", "arset": []string{"*"}}
	if !associationMapEquals(first, want) {
		t.Fatalf("result[0] = %#v, want %#v", first, want)
	}
}

package builtin_test

import (
	"fmt"

	papop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
)

func argsForSingleBuiltinNodeName(op papop.Op, nodeName string) (arg.Args, error) {
	formalParameters := op.GetFormalParameters()
	if len(formalParameters) != 1 {
		return arg.Args{}, fmt.Errorf("operation %s formal parameter count = %d, want 1", op.GetName(), len(formalParameters))
	}

	args := arg.NewArgs()
	return args.Put(formalParameters[0], nodeName)
}

func associationMapEquals(actual, want map[string]any) bool {
	actualARs, ok := actual["arset"].([]string)
	if !ok {
		return false
	}
	wantARs, ok := want["arset"].([]string)
	if !ok {
		return false
	}
	if actual["ua"] != want["ua"] || actual["target"] != want["target"] {
		return false
	}
	if len(actualARs) != len(wantARs) {
		return false
	}
	for i := range actualARs {
		if actualARs[i] != wantARs[i] {
			return false
		}
	}
	return true
}

package operation

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var (
	testParamA   = param.NewOptionalFormalParameter("a", typepkg.STRING_TYPE, false)
	testParamB   = param.NewOptionalFormalParameter("b", typepkg.STRING_TYPE, false)
	testParamID  = param.NewFormalParameter("id", typepkg.LONG_TYPE)
	testNodeName = param.NewNodeNameFormalParameter("nodeName").FormalParameter
	testNodeID   = param.NewNodeIDFormalParameter("nodeId").FormalParameter
)

func opNoEventParams(params []param.FormalParameter) Op {
	op := AdminOperation{Operation: NewOperation("test", typepkg.VOID_TYPE, params, nil)}
	op.Operation.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

func opWithEventParams(params []param.FormalParameter, eventParams []param.FormalParameter) Op {
	op := AdminOperation{Operation: NewOperationWithEvents("test", typepkg.VOID_TYPE, params, eventParams, nil)}
	op.Operation.WithExecutor(func(_ modification.PolicyMachine, _ policyctx.UserContext, _ arg.Args) (any, error) {
		return nil, nil
	})
	return op
}

func TestValidateArgs(t *testing.T) {
	t.Run("exactMatchReturnsTypedArgs", func(t *testing.T) {
		op := opNoEventParams([]param.FormalParameter{testParamA, testParamB})

		args, err := op.ValidateArgs(map[string]any{"a": "foo", "b": "bar"})
		if err != nil {
			t.Fatalf("ValidateArgs() error = %v", err)
		}

		gotA, _ := args.Get(testParamA)
		gotB, _ := args.Get(testParamB)
		if gotA != "foo" || gotB != "bar" {
			t.Fatalf("typed args mismatch: got a=%v b=%v", gotA, gotB)
		}
	})

	t.Run("missingNodeFormalParameterThrows", func(t *testing.T) {
		op := opNoEventParams([]param.FormalParameter{testNodeName, testParamA})
		if _, err := op.ValidateArgs(map[string]any{"a": "foo"}); err == nil {
			t.Fatal("expected error for missing node formal parameter")
		}
	})

	t.Run("missingNonRequiredParamSucceeds", func(t *testing.T) {
		op := opNoEventParams([]param.FormalParameter{testNodeName, testParamA})

		args, err := op.ValidateArgs(map[string]any{"nodeName": "n1"})
		if err != nil {
			t.Fatalf("ValidateArgs() error = %v", err)
		}

		got, _ := args.Get(testNodeName)
		if got != "n1" {
			t.Fatalf("nodeName mismatch: got %v", got)
		}
	})

	t.Run("mixedParamsOnlyNodeRequired", func(t *testing.T) {
		op := opNoEventParams([]param.FormalParameter{testNodeName, testNodeID, testParamA, testParamB})

		args, err := op.ValidateArgs(map[string]any{"nodeName": "n1", "nodeId": int64(42)})
		if err != nil {
			t.Fatalf("ValidateArgs() error = %v", err)
		}

		gotName, _ := args.Get(testNodeName)
		gotID, _ := args.Get(testNodeID)
		if gotName != "n1" || gotID != int64(42) {
			t.Fatalf("mixed args mismatch: got nodeName=%v nodeId=%v", gotName, gotID)
		}
	})

	t.Run("unexpectedArgThrows", func(t *testing.T) {
		op := opNoEventParams([]param.FormalParameter{testParamA})
		if _, err := op.ValidateArgs(map[string]any{"a": "foo", "extra": "val"}); err == nil {
			t.Fatal("expected error for unexpected arg")
		}
	})

	t.Run("wrongTypeThrows", func(t *testing.T) {
		op := opNoEventParams([]param.FormalParameter{testParamID})
		if _, err := op.ValidateArgs(map[string]any{"id": "not-a-long"}); err == nil {
			t.Fatal("expected error for wrong type")
		}
	})

	t.Run("emptyArgsOkForNoParamOperation", func(t *testing.T) {
		op := opNoEventParams([]param.FormalParameter{})

		args, err := op.ValidateArgs(map[string]any{})
		if err != nil {
			t.Fatalf("ValidateArgs() error = %v", err)
		}
		if len(args.ToMap()) != 0 {
			t.Fatalf("expected empty args map, got %v", args.ToMap())
		}
	})
}

func TestValidateEventContextArgs(t *testing.T) {
	t.Run("fullEventParamSetReturnsTypedArgs", func(t *testing.T) {
		op := opWithEventParams(
			[]param.FormalParameter{testParamA, testParamB},
			[]param.FormalParameter{testParamID, testParamA, testParamB},
		)

		args, err := op.ValidateEventContextArgs(map[string]any{"id": int64(42), "a": "foo", "b": "bar"})
		if err != nil {
			t.Fatalf("ValidateEventContextArgs() error = %v", err)
		}

		gotID, _ := args.Get(testParamID)
		gotA, _ := args.Get(testParamA)
		gotB, _ := args.Get(testParamB)
		if gotID != int64(42) || gotA != "foo" || gotB != "bar" {
			t.Fatalf("event args mismatch: got id=%v a=%v b=%v", gotID, gotA, gotB)
		}
	})

	t.Run("subsetOfEventParamsIsAccepted", func(t *testing.T) {
		op := opWithEventParams(
			[]param.FormalParameter{testParamA, testParamB},
			[]param.FormalParameter{testParamID, testParamA, testParamB},
		)

		args, err := op.ValidateEventContextArgs(map[string]any{"a": "foo", "b": "bar"})
		if err != nil {
			t.Fatalf("ValidateEventContextArgs() error = %v", err)
		}

		gotA, _ := args.Get(testParamA)
		gotB, _ := args.Get(testParamB)
		if gotA != "foo" || gotB != "bar" {
			t.Fatalf("event subset mismatch: got a=%v b=%v", gotA, gotB)
		}
	})

	t.Run("emptyArgsIsAcceptedAsSubset", func(t *testing.T) {
		op := opWithEventParams(
			[]param.FormalParameter{testParamA},
			[]param.FormalParameter{testParamID, testParamA},
		)

		args, err := op.ValidateEventContextArgs(map[string]any{})
		if err != nil {
			t.Fatalf("ValidateEventContextArgs() error = %v", err)
		}
		if len(args.ToMap()) != 0 {
			t.Fatalf("expected empty event args map, got %v", args.ToMap())
		}
	})

	t.Run("argNotInEventParamsThrows", func(t *testing.T) {
		op := opWithEventParams(
			[]param.FormalParameter{testParamA},
			[]param.FormalParameter{testParamA, testParamB},
		)
		if _, err := op.ValidateEventContextArgs(map[string]any{"a": "foo", "extra": "val"}); err == nil {
			t.Fatal("expected error for unexpected event arg")
		}
	})

	t.Run("wrongTypeForEventOnlyParamThrows", func(t *testing.T) {
		op := opWithEventParams(
			[]param.FormalParameter{testParamA},
			[]param.FormalParameter{testParamID, testParamA},
		)
		if _, err := op.ValidateEventContextArgs(map[string]any{"id": "not-a-long", "a": "foo"}); err == nil {
			t.Fatal("expected error for wrong event-only arg type")
		}
	})

	t.Run("whenNoEventParamsSetDefaultsToParameters", func(t *testing.T) {
		op := opNoEventParams([]param.FormalParameter{testParamA, testParamB})

		args, err := op.ValidateEventContextArgs(map[string]any{"a": "foo"})
		if err != nil {
			t.Fatalf("ValidateEventContextArgs() error = %v", err)
		}

		gotA, _ := args.Get(testParamA)
		if gotA != "foo" {
			t.Fatalf("default event params mismatch: got a=%v", gotA)
		}
	})
}

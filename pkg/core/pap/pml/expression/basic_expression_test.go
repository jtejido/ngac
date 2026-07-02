package expression_test

import (
	"reflect"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlctx "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestBasicExpressions(t *testing.T) {
	pap := newExpressionTestPAP(t)
	ctx, err := pmlctx.NewExecutionContext(nil, pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}

	t.Run("PlusExpression", func(t *testing.T) {
		expr := expression.NewPlusExpression(literal.NewStringLiteralExpression("a"), literal.NewStringLiteralExpression("b"))
		got, err := expr.Execute(ctx, pap.PAP)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if got != "ab" {
			t.Fatalf("Execute() = %#v, want %q", got, "ab")
		}
	})

	t.Run("EqualsExpression", func(t *testing.T) {
		expr := expression.NewEqualsExpression(
			literal.NewStringLiteralExpression("a"),
			literal.NewStringLiteralExpression("a"),
			true,
		)
		got, err := expr.Execute(ctx, pap.PAP)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if got != true {
			t.Fatalf("Execute() = %#v, want %v", got, true)
		}
	})

	t.Run("LogicalExpression", func(t *testing.T) {
		expr := expression.NewLogicalExpression(
			literal.NewBoolLiteralExpression(true),
			literal.NewBoolLiteralExpression(false),
			true,
		)
		got, err := expr.Execute(ctx, pap.PAP)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if got != false {
			t.Fatalf("Execute() = %#v, want %v", got, false)
		}
	})

	t.Run("NegatedExpression", func(t *testing.T) {
		expr := expression.NewNegatedExpression(literal.NewBoolLiteralExpression(true))
		got, err := expr.Execute(ctx, pap.PAP)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if got != false {
			t.Fatalf("Execute() = %#v, want %v", got, false)
		}
		cast, err := expr.AsType(typepkg.BOOLEAN_TYPE)
		if err != nil {
			t.Fatalf("AsType() error = %v", err)
		}
		if !reflect.DeepEqual(cast, expr) {
			t.Fatalf("AsType() = %#v, want %#v", cast, expr)
		}
	})

	t.Run("ParenExpression", func(t *testing.T) {
		expr := expression.NewParenExpression(expression.NewLogicalExpression(
			literal.NewBoolLiteralExpression(false),
			literal.NewBoolLiteralExpression(true),
			false,
		))
		got, err := expr.Execute(ctx, pap.PAP)
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if got != true {
			t.Fatalf("Execute() = %#v, want %v", got, true)
		}
	})
}

func newExpressionTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

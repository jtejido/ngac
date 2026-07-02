package expression_test

import (
	"reflect"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
)

func TestNegatedExpression(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `!true`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	negatedExpression, ok := actual.(expression.NegatedExpression)
	if !ok {
		t.Fatalf("expression type = %T, want NegatedExpression", actual)
	}
	want := expression.NewNegatedExpression(literal.NewBoolLiteralExpression(true))
	if !reflect.DeepEqual(want, negatedExpression) {
		t.Fatalf("expression = %#v, want %#v", negatedExpression, want)
	}

	value := executeExpression(t, negatedExpression)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

func TestNegatedExpressionAsType(t *testing.T) {
	negatedExpression := expression.NewNegatedExpression(literal.NewBoolLiteralExpression(true))

	asBooleanType, err := negatedExpression.AsType(typepkg.BOOLEAN_TYPE)
	if err != nil {
		t.Fatalf("AsType(BOOLEAN_TYPE) error = %v", err)
	}
	if !reflect.DeepEqual(negatedExpression, asBooleanType) {
		t.Fatalf("AsType(BOOLEAN_TYPE) = %#v, want %#v", asBooleanType, negatedExpression)
	}

	asObjectType, err := negatedExpression.AsType(typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("AsType(ANY_TYPE) error = %v", err)
	}
	if !reflect.DeepEqual(negatedExpression, asObjectType) {
		t.Fatalf("AsType(ANY_TYPE) = %#v, want %#v", asObjectType, negatedExpression)
	}

	if _, err := negatedExpression.AsType(typepkg.STRING_TYPE); err == nil {
		t.Fatal("AsType(STRING_TYPE) error = nil, want UnexpectedExpressionTypeException")
	} else if _, ok := err.(*pmlexception.UnexpectedExpressionTypeException); !ok {
		t.Fatalf("AsType(STRING_TYPE) error = %T, want *UnexpectedExpressionTypeException", err)
	}
}

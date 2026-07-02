package expression_test

import (
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
)

func TestParenExpression(t *testing.T) {
	cases := []struct {
		input string
		want  bool
	}{
		{`true && (true || false)`, true},
		{`(false || false) && (true || false)`, false},
		{`(false || false) || (true || false)`, true},
		{`!(false || false) && (true || false)`, true},
		{`!(false || false) && (false || false || true)`, true},
		{`!(false || false) && (false || false || true) && false`, false},
	}

	for _, tc := range cases {
		actual, visitorCtx := compileExpressionExpected(t, tc.input, typepkg.BOOLEAN_TYPE)
		if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
			t.Fatalf("input %q error count = %d, want 0", tc.input, got)
		}
		value := executeExpression(t, actual)
		if value != tc.want {
			t.Fatalf("input %q Execute() = %#v, want %v", tc.input, value, tc.want)
		}
	}
}

func TestComplexParen(t *testing.T) {
	actual, visitorCtx := compileExpressionExpected(t, `((true || (true && false)) && (false || (false && true)))`, typepkg.BOOLEAN_TYPE)
	if got := len(visitorCtx.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	value := executeExpression(t, actual)
	if value != false {
		t.Fatalf("Execute() = %#v, want %v", value, false)
	}
}

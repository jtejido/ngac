package expression_test

import (
	"reflect"
	"testing"

	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
)

func TestTypeCoercionStringToObjectCoercion(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	stringExpr := literal.NewStringLiteralExpression("test")
	objectExpr, err := stringExpr.AsType(typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("stringExpr.AsType(ANY_TYPE) error = %v", err)
	}

	result, err := objectExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("objectExpr.Execute() error = %v", err)
	}
	if result != "test" {
		t.Fatalf("objectExpr.Execute() = %#v, want %q", result, "test")
	}
	if _, ok := result.(string); !ok {
		t.Fatalf("objectExpr.Execute() type = %T, want string", result)
	}

	if !stringExpr.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("stringExpr.Type() = %s, want %s", stringExpr.Type().Name(), typepkg.STRING_TYPE.Name())
	}
}

func TestTypeCoercionListTypeCoercion(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	stringElements := []expression.Expression{
		literal.NewStringLiteralExpression("a"),
		literal.NewStringLiteralExpression("b"),
	}
	stringArray := literal.NewArrayLiteralExpression(stringElements, typepkg.STRING_TYPE)

	objectArray, err := stringArray.AsType(typepkg.ListOf(typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("stringArray.AsType(list<any>) error = %v", err)
	}

	resultAny, err := objectArray.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("objectArray.Execute() error = %v", err)
	}
	requireSequence(t, resultAny, "a", "b")

	if !stringArray.Type().Equals(typepkg.ListOf(typepkg.STRING_TYPE)) {
		t.Fatalf("stringArray.Type() = %s, want %s", stringArray.Type().Name(), typepkg.ListOf(typepkg.STRING_TYPE).Name())
	}
}

func TestTypeCoercionMapTypeCoercion(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	entries := map[expression.Expression]expression.Expression{
		literal.NewStringLiteralExpression("key1"): literal.NewStringLiteralExpression("value1"),
		literal.NewStringLiteralExpression("key2"): literal.NewStringLiteralExpression("value2"),
	}
	stringMap := literal.NewMapLiteralExpression(entries, typepkg.STRING_TYPE, typepkg.STRING_TYPE)

	objectMap, err := stringMap.AsType(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("stringMap.AsType(map[string]any) error = %v", err)
	}

	resultAny, err := objectMap.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("objectMap.Execute() error = %v", err)
	}
	requireMapLen(t, resultAny, 2)
	requireMapValue(t, resultAny, "key1", "value1")
	requireMapValue(t, resultAny, "key2", "value2")

	if !stringMap.Type().Equals(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE)) {
		t.Fatalf("stringMap.Type() = %s, want %s", stringMap.Type().Name(), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE).Name())
	}
}

func TestTypeCoercionNestedCollectionCoercion(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	innerElements := []expression.Expression{
		literal.NewStringLiteralExpression("inner1"),
		literal.NewStringLiteralExpression("inner2"),
	}
	innerArray := literal.NewArrayLiteralExpression(innerElements, typepkg.STRING_TYPE)

	outerElements := []expression.Expression{innerArray}
	outerArray := literal.NewArrayLiteralExpression(outerElements, typepkg.ListOf(typepkg.STRING_TYPE))

	coercedArray, err := outerArray.AsType(typepkg.ListOf(typepkg.ListOf(typepkg.ANY_TYPE)))
	if err != nil {
		t.Fatalf("outerArray.AsType(list<list<any>>) error = %v", err)
	}

	resultAny, err := coercedArray.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("coercedArray.Execute() error = %v", err)
	}
	requireSequenceLen(t, resultAny, 1)
	innerResult := sequenceValue(t, resultAny, 0)
	requireSequence(t, innerResult, "inner1", "inner2")
}

func TestTypeCoercionCoercionInPML(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)
	visitorContext := newExpressionVisitorContext(t)

	expr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `{"stringList": ["a", "b", "c"], "mixedList": ["x", true]}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ListOf(typepkg.ANY_TYPE)))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	resultAny, err := expr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("expr.Execute() error = %v", err)
	}
	requireMapLen(t, resultAny, 2)

	stringList := mapValue(t, resultAny, "stringList")
	requireSequence(t, stringList, "a", "b", "c")

	mixedList := mapValue(t, resultAny, "mixedList")
	requireSequence(t, mixedList, "x", true)
}

func TestTypeCoercionCoercionWithComplexExpressions(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)
	visitorContext := newExpressionVisitorContext(t)

	expr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `{"result": ["test", true && false]}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ListOf(typepkg.ANY_TYPE)))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	resultAny, err := expr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("expr.Execute() error = %v", err)
	}
	resultList := mapValue(t, resultAny, "result")
	requireSequence(t, resultList, "test", false)
}

func TestTypeCoercionObjectToPrimitiveTypeCoercion(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)
	visitorContext := newExpressionVisitorContext(t)

	expr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `{"obj1": "string value", "obj2": true}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	resultAny, err := expr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("expr.Execute() error = %v", err)
	}

	stringValue := mapValue(t, resultAny, "obj1")
	boolValue := mapValue(t, resultAny, "obj2")

	if stringValue != "string value" {
		t.Fatalf("obj1 = %#v, want %q", stringValue, "string value")
	}
	if boolValue != true {
		t.Fatalf("obj2 = %#v, want %v", boolValue, true)
	}
}

func requireSequence(t *testing.T, seq any, expected ...any) {
	t.Helper()
	requireSequenceLen(t, seq, len(expected))
	for i, want := range expected {
		if got := sequenceValue(t, seq, i); !reflect.DeepEqual(got, want) {
			t.Fatalf("seq[%d] = %#v, want %#v", i, got, want)
		}
	}
}

func requireSequenceLen(t *testing.T, seq any, want int) {
	t.Helper()
	value := reflect.ValueOf(seq)
	if !value.IsValid() || (value.Kind() != reflect.Slice && value.Kind() != reflect.Array) {
		t.Fatalf("sequence type = %T, want slice/array", seq)
	}
	if value.Len() != want {
		t.Fatalf("len(sequence) = %d, want %d", value.Len(), want)
	}
}

func sequenceValue(t *testing.T, seq any, index int) any {
	t.Helper()
	value := reflect.ValueOf(seq)
	if !value.IsValid() || (value.Kind() != reflect.Slice && value.Kind() != reflect.Array) {
		t.Fatalf("sequence type = %T, want slice/array", seq)
	}
	return value.Index(index).Interface()
}

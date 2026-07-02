package expression_test

import (
	"reflect"
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
)

func TestTypeCompatibilityAllTypesCastableToObjectType(t *testing.T) {
	if !typepkg.STRING_TYPE.IsCastableTo(typepkg.ANY_TYPE) {
		t.Fatal("STRING_TYPE.IsCastableTo(ANY_TYPE) = false, want true")
	}
	if !typepkg.BOOLEAN_TYPE.IsCastableTo(typepkg.ANY_TYPE) {
		t.Fatal("BOOLEAN_TYPE.IsCastableTo(ANY_TYPE) = false, want true")
	}
	if !typepkg.ListOf(typepkg.STRING_TYPE).IsCastableTo(typepkg.ANY_TYPE) {
		t.Fatal("ListOf(STRING_TYPE).IsCastableTo(ANY_TYPE) = false, want true")
	}
	if !typepkg.MapOf(typepkg.STRING_TYPE, typepkg.BOOLEAN_TYPE).IsCastableTo(typepkg.ANY_TYPE) {
		t.Fatal("MapOf(STRING_TYPE, BOOLEAN_TYPE).IsCastableTo(ANY_TYPE) = false, want true")
	}
	if !typepkg.ANY_TYPE.IsCastableTo(typepkg.ANY_TYPE) {
		t.Fatal("ANY_TYPE.IsCastableTo(ANY_TYPE) = false, want true")
	}
	if !typepkg.ListOf(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.BOOLEAN_TYPE)).IsCastableTo(typepkg.ANY_TYPE) {
		t.Fatal("nested list/map IsCastableTo(ANY_TYPE) = false, want true")
	}
	if !typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ListOf(typepkg.BOOLEAN_TYPE)).IsCastableTo(typepkg.ANY_TYPE) {
		t.Fatal("nested map/list IsCastableTo(ANY_TYPE) = false, want true")
	}
}

func TestTypeCompatibilityObjectTypeAsSourceType(t *testing.T) {
	if !typepkg.ANY_TYPE.IsCastableTo(typepkg.STRING_TYPE) {
		t.Fatal("ANY_TYPE.IsCastableTo(STRING_TYPE) = false, want true")
	}
	if !typepkg.ANY_TYPE.IsCastableTo(typepkg.BOOLEAN_TYPE) {
		t.Fatal("ANY_TYPE.IsCastableTo(BOOLEAN_TYPE) = false, want true")
	}
	if !typepkg.ANY_TYPE.IsCastableTo(typepkg.ListOf(typepkg.STRING_TYPE)) {
		t.Fatal("ANY_TYPE.IsCastableTo(ListOf(STRING_TYPE)) = false, want true")
	}
	if !typepkg.ANY_TYPE.IsCastableTo(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.BOOLEAN_TYPE)) {
		t.Fatal("ANY_TYPE.IsCastableTo(MapOf(STRING_TYPE, BOOLEAN_TYPE)) = false, want true")
	}
}

func TestTypeCompatibilityObjectTypeCastMethod(t *testing.T) {
	stringValue := any("test")
	booleanValue := any(true)
	listValue := any([]string{"a", "b", "c"})
	mapValueAny := any(map[string]string{"key1": "value1", "key2": "value2"})

	actual, err := typepkg.ANY_TYPE.Cast(stringValue)
	if err != nil {
		t.Fatalf("ANY_TYPE.Cast(string) error = %v", err)
	}
	if !reflect.DeepEqual(stringValue, actual) {
		t.Fatalf("ANY_TYPE.Cast(string) = %#v, want %#v", actual, stringValue)
	}

	actual, err = typepkg.ANY_TYPE.Cast(booleanValue)
	if err != nil {
		t.Fatalf("ANY_TYPE.Cast(bool) error = %v", err)
	}
	if !reflect.DeepEqual(booleanValue, actual) {
		t.Fatalf("ANY_TYPE.Cast(bool) = %#v, want %#v", actual, booleanValue)
	}

	actual, err = typepkg.ANY_TYPE.Cast(listValue)
	if err != nil {
		t.Fatalf("ANY_TYPE.Cast(list) error = %v", err)
	}
	if !reflect.DeepEqual(listValue, actual) {
		t.Fatalf("ANY_TYPE.Cast(list) = %#v, want %#v", actual, listValue)
	}

	actual, err = typepkg.ANY_TYPE.Cast(mapValueAny)
	if err != nil {
		t.Fatalf("ANY_TYPE.Cast(map) error = %v", err)
	}
	if !reflect.DeepEqual(mapValueAny, actual) {
		t.Fatalf("ANY_TYPE.Cast(map) = %#v, want %#v", actual, mapValueAny)
	}

	actual, err = typepkg.ANY_TYPE.Cast(nil)
	if err != nil {
		t.Fatalf("ANY_TYPE.Cast(nil) error = %v", err)
	}
	if actual != nil {
		t.Fatalf("ANY_TYPE.Cast(nil) = %#v, want nil", actual)
	}
}

func TestTypeCompatibilityObjectTypeCastToMethod(t *testing.T) {
	anyType := typepkg.AnyType{}

	actual, err := anyType.CastTo("test", typepkg.STRING_TYPE)
	if err != nil {
		t.Fatalf("CastTo(string, STRING_TYPE) error = %v", err)
	}
	if actual != "test" {
		t.Fatalf("CastTo(string, STRING_TYPE) = %#v, want %q", actual, "test")
	}

	actual, err = anyType.CastTo(true, typepkg.BOOLEAN_TYPE)
	if err != nil {
		t.Fatalf("CastTo(bool, BOOLEAN_TYPE) error = %v", err)
	}
	if actual != true {
		t.Fatalf("CastTo(bool, BOOLEAN_TYPE) = %#v, want %v", actual, true)
	}

	actual, err = anyType.CastTo(nil, typepkg.STRING_TYPE)
	if err != nil {
		t.Fatalf("CastTo(nil, STRING_TYPE) error = %v", err)
	}
	if actual != nil {
		t.Fatalf("CastTo(nil, STRING_TYPE) = %#v, want nil", actual)
	}
}

func TestTypeCompatibilityCompileExpressionsWithObjectTypeExpected(t *testing.T) {
	visitorContext := newExpressionVisitorContext(t)

	stringExpr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `"test"`), typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(string, ANY_TYPE) error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count after string expr = %d, want 0", got)
	}
	if !stringExpr.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("stringExpr.Type() = %s, want %s", stringExpr.Type().Name(), typepkg.STRING_TYPE.Name())
	}

	visitorContext = newExpressionVisitorContext(t)
	boolExpr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `true`), typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(bool, ANY_TYPE) error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count after bool expr = %d, want 0", got)
	}
	if !boolExpr.Type().Equals(typepkg.BOOLEAN_TYPE) {
		t.Fatalf("boolExpr.Type() = %s, want %s", boolExpr.Type().Name(), typepkg.BOOLEAN_TYPE.Name())
	}
}

func TestTypeCompatibilityCompileHeterogeneousCollections(t *testing.T) {
	visitorContext := newExpressionVisitorContext(t)

	arrayExpr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `["a", "value", true]`), typepkg.ListOf(typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected(array) error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("array error count = %d, want 0", got)
	}
	if _, ok := arrayExpr.(literal.ArrayLiteralExpression); !ok {
		t.Fatalf("arrayExpr type = %T, want ArrayLiteralExpression", arrayExpr)
	}
	if !arrayExpr.Type().Equals(typepkg.ListOf(typepkg.ANY_TYPE)) {
		t.Fatalf("arrayExpr.Type() = %s, want %s", arrayExpr.Type().Name(), typepkg.ListOf(typepkg.ANY_TYPE).Name())
	}

	visitorContext = newExpressionVisitorContext(t)
	mapExpr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `{"string": "value", "string2": "value2", "boolean": true}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected(map) error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("map error count = %d, want 0", got)
	}
	if _, ok := mapExpr.(literal.MapLiteralExpression); !ok {
		t.Fatalf("mapExpr type = %T, want MapLiteralExpression", mapExpr)
	}
	if !mapExpr.Type().Equals(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE)) {
		t.Fatalf("mapExpr.Type() = %s, want %s", mapExpr.Type().Name(), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE).Name())
	}
}

func TestTypeCompatibilityExecuteExpressionsWithObjectType(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	stringExpr := literal.NewStringLiteralExpression("test")
	stringResult, err := stringExpr.AsType(typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("stringExpr.AsType(ANY_TYPE) error = %v", err)
	}
	actual, err := stringResult.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("stringResult.Execute() error = %v", err)
	}
	if actual != "test" {
		t.Fatalf("stringResult.Execute() = %#v, want %q", actual, "test")
	}

	boolExpr := literal.NewBoolLiteralExpression(true)
	boolResult, err := boolExpr.AsType(typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("boolExpr.AsType(ANY_TYPE) error = %v", err)
	}
	actual, err = boolResult.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("boolResult.Execute() error = %v", err)
	}
	if actual != true {
		t.Fatalf("boolResult.Execute() = %#v, want %v", actual, true)
	}
}

func TestTypeCompatibilityExecuteHeterogeneousCollections(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	arrayElements := []expression.Expression{
		literal.NewStringLiteralExpression("string"),
		literal.NewStringLiteralExpression("value"),
		literal.NewBoolLiteralExpression(true),
	}
	arrayExpr := literal.NewArrayLiteralExpression(arrayElements, typepkg.ANY_TYPE)
	arrayResult, err := arrayExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("arrayExpr.Execute() error = %v", err)
	}
	requireSequence(t, arrayResult, "string", "value", true)

	mapEntries := map[expression.Expression]expression.Expression{
		literal.NewStringLiteralExpression("string"):  literal.NewStringLiteralExpression("value"),
		literal.NewStringLiteralExpression("string2"): literal.NewStringLiteralExpression("value2"),
		literal.NewStringLiteralExpression("boolean"): literal.NewBoolLiteralExpression(true),
	}
	mapExpr := literal.NewMapLiteralExpression(mapEntries, typepkg.STRING_TYPE, typepkg.ANY_TYPE)
	mapResult, err := mapExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("mapExpr.Execute() error = %v", err)
	}
	requireMapLen(t, mapResult, 3)
	requireMapValue(t, mapResult, "string", "value")
	requireMapValue(t, mapResult, "string2", "value2")
	requireMapValue(t, mapResult, "boolean", true)
}

func TestTypeCompatibilityNestedHeterogeneousStructures(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	innerArray1 := literal.NewArrayLiteralExpression([]expression.Expression{
		literal.NewStringLiteralExpression("a"),
		literal.NewBoolLiteralExpression(true),
	}, typepkg.ANY_TYPE)
	innerArray2 := literal.NewArrayLiteralExpression([]expression.Expression{
		literal.NewBoolLiteralExpression(true),
		literal.NewStringLiteralExpression("b"),
	}, typepkg.ANY_TYPE)
	innerMap := literal.NewMapLiteralExpression(
		map[expression.Expression]expression.Expression{
			literal.NewStringLiteralExpression("key1"): literal.NewStringLiteralExpression("value1"),
			literal.NewStringLiteralExpression("key2"): literal.NewBoolLiteralExpression(true),
		},
		typepkg.STRING_TYPE,
		typepkg.ANY_TYPE,
	)
	outerMap := literal.NewMapLiteralExpression(
		map[expression.Expression]expression.Expression{
			literal.NewStringLiteralExpression("array1"):    innerArray1,
			literal.NewStringLiteralExpression("array2"):    innerArray2,
			literal.NewStringLiteralExpression("map"):       innerMap,
			literal.NewStringLiteralExpression("primitive"): literal.NewBoolLiteralExpression(false),
		},
		typepkg.STRING_TYPE,
		typepkg.ANY_TYPE,
	)

	result, err := outerMap.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("outerMap.Execute() error = %v", err)
	}

	requireMapLen(t, result, 4)
	requireSequence(t, mapValue(t, result, "array1"), "a", true)
	requireSequence(t, mapValue(t, result, "array2"), true, "b")

	mapResult := mapValue(t, result, "map")
	requireMapLen(t, mapResult, 2)
	requireMapValue(t, mapResult, "key1", "value1")
	requireMapValue(t, mapResult, "key2", true)

	requireMapValue(t, result, "primitive", false)
}

func TestTypeCompatibilityEmptyCollections(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	emptyArrayExpr := literal.NewArrayLiteralExpression([]expression.Expression{}, typepkg.ANY_TYPE)
	emptyArrayResult, err := emptyArrayExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("emptyArrayExpr.Execute() error = %v", err)
	}
	requireSequenceLen(t, emptyArrayResult, 0)

	emptyMapExpr := literal.NewMapLiteralExpression(map[expression.Expression]expression.Expression{}, typepkg.ANY_TYPE, typepkg.ANY_TYPE)
	emptyMapResult, err := emptyMapExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("emptyMapExpr.Execute() error = %v", err)
	}
	requireMapLen(t, emptyMapResult, 0)
}

func TestTypeCompatibilityNullValues(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	nullExpr := testNullExpression{}
	mapExpr := literal.NewMapLiteralExpression(
		map[expression.Expression]expression.Expression{
			literal.NewStringLiteralExpression("nullKey"):    nullExpr,
			literal.NewStringLiteralExpression("nonNullKey"): literal.NewStringLiteralExpression("value"),
		},
		typepkg.STRING_TYPE,
		typepkg.ANY_TYPE,
	)

	mapResult, err := mapExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("mapExpr.Execute() error = %v", err)
	}

	requireMapLen(t, mapResult, 2)
	if got := mapValue(t, mapResult, "nullKey"); got != nil {
		t.Fatalf("map[\"nullKey\"] = %#v, want nil", got)
	}
	requireMapValue(t, mapResult, "nonNullKey", "value")
}

type testNullExpression struct{}

func (testNullExpression) Type() typepkg.Type { return typepkg.ANY_TYPE }

func (testNullExpression) Execute(*pmlcontext.ExecutionContext, pap.Runtime) (any, error) {
	return nil, nil
}

func (testNullExpression) ToFormattedString(int) string { return "null" }

func (e testNullExpression) String() string { return e.ToFormattedString(0) }

func (e testNullExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}

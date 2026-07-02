package expression_test

import (
	"reflect"
	"strings"
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	referenceexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestAnyTypeErrorHandlingNullValueHandling(t *testing.T) {
	if value, err := typepkg.ANY_TYPE.Cast(nil); err != nil {
		t.Fatalf("ANY_TYPE.Cast(nil) error = %v", err)
	} else if value != nil {
		t.Fatalf("ANY_TYPE.Cast(nil) = %#v, want nil", value)
	}

	anyType := typepkg.AnyType{}

	for _, targetType := range []typepkg.Type{
		typepkg.STRING_TYPE,
		typepkg.BOOLEAN_TYPE,
		typepkg.ListOf(typepkg.STRING_TYPE),
		typepkg.MapOf(typepkg.STRING_TYPE, typepkg.BOOLEAN_TYPE),
	} {
		actual, err := anyType.CastTo(nil, targetType)
		if err != nil {
			t.Fatalf("CastTo(nil, %s) error = %v", targetType.Name(), err)
		}
		if actual != nil {
			t.Fatalf("CastTo(nil, %s) = %#v, want nil", targetType.Name(), actual)
		}
	}
}

func TestAnyTypeErrorHandlingInvalidCastFailures(t *testing.T) {
	_, err := typepkg.BOOLEAN_TYPE.Cast("not a boolean")
	if err == nil {
		t.Fatal("BOOLEAN_TYPE.Cast(string) error = nil, want error")
	}
	if !strings.Contains(err.Error(), "Cannot cast") {
		t.Fatalf("BOOLEAN_TYPE.Cast(string) error = %q, want substring %q", err.Error(), "Cannot cast")
	}
}

func TestAnyTypeErrorHandlingObjectTypeCasting(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	stringExpr := literal.NewStringLiteralExpression("test")
	boolExpr := literal.NewBoolLiteralExpression(true)

	objectStringExpr, err := stringExpr.AsType(typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("stringExpr.AsType(ANY_TYPE) error = %v", err)
	}
	objectBoolExpr, err := boolExpr.AsType(typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("boolExpr.AsType(ANY_TYPE) error = %v", err)
	}

	actual, err := objectStringExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("objectStringExpr.Execute() error = %v", err)
	}
	if actual != "test" {
		t.Fatalf("objectStringExpr.Execute() = %#v, want %q", actual, "test")
	}

	actual, err = objectBoolExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("objectBoolExpr.Execute() error = %v", err)
	}
	if actual != true {
		t.Fatalf("objectBoolExpr.Execute() = %#v, want %v", actual, true)
	}

	if !stringExpr.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("stringExpr.Type() = %s, want %s", stringExpr.Type().Name(), typepkg.STRING_TYPE.Name())
	}
	if !boolExpr.Type().Equals(typepkg.BOOLEAN_TYPE) {
		t.Fatalf("boolExpr.Type() = %s, want %s", boolExpr.Type().Name(), typepkg.BOOLEAN_TYPE.Name())
	}
}

func TestAnyTypeErrorHandlingVariableWithObjectType(t *testing.T) {
	visitorContext := newExpressionVisitorContext(t)
	if err := visitorContext.Scope().AddVariable("objVar", compiler.NewVariable("objVar", typepkg.ANY_TYPE, false)); err != nil {
		t.Fatalf("AddVariable(objVar) error = %v", err)
	}

	ctx := parseExpression(t, `objVar`)

	expr1, err := visitorpkg.CompileExpressionExpected(visitorContext, ctx, typepkg.ANY_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(ANY_TYPE) error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count after ANY_TYPE compile = %d, want 0", got)
	}
	want := referenceexpr.NewVariableReferenceExpression("objVar", typepkg.ANY_TYPE)
	if !reflect.DeepEqual(want, expr1) {
		t.Fatalf("expr1 = %#v, want %#v", expr1, want)
	}

	expr2, err := visitorpkg.CompileExpressionExpected(newExpressionVisitorContextWithVar(t, "objVar", typepkg.ANY_TYPE), ctx, typepkg.STRING_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(STRING_TYPE) error = %v", err)
	}
	if !expr2.Type().Equals(typepkg.STRING_TYPE) {
		t.Fatalf("expr2.Type() = %s, want %s", expr2.Type().Name(), typepkg.STRING_TYPE.Name())
	}

	expr3, err := visitorpkg.CompileExpressionExpected(newExpressionVisitorContextWithVar(t, "objVar", typepkg.ANY_TYPE), ctx, typepkg.BOOLEAN_TYPE)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(BOOLEAN_TYPE) error = %v", err)
	}
	if !expr3.Type().Equals(typepkg.BOOLEAN_TYPE) {
		t.Fatalf("expr3.Type() = %s, want %s", expr3.Type().Name(), typepkg.BOOLEAN_TYPE.Name())
	}

	listType := typepkg.ListOf(typepkg.STRING_TYPE)
	expr4, err := visitorpkg.CompileExpressionExpected(newExpressionVisitorContextWithVar(t, "objVar", typepkg.ANY_TYPE), ctx, listType)
	if err != nil {
		t.Fatalf("CompileExpressionExpected(list<string>) error = %v", err)
	}
	if !expr4.Type().Equals(listType) {
		t.Fatalf("expr4.Type() = %s, want %s", expr4.Type().Name(), listType.Name())
	}
}

func TestAnyTypeErrorHandlingCollectionTypeConsistency(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	elements := []expression.Expression{
		literal.NewStringLiteralExpression("text"),
		literal.NewStringLiteralExpression("another"),
		literal.NewBoolLiteralExpression(true),
	}

	array := literal.NewArrayLiteralExpression(elements, typepkg.ANY_TYPE)
	resultAny, err := array.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("array.Execute() error = %v", err)
	}
	result := sequenceAsSlice(t, resultAny)

	if _, ok := result[0].(string); !ok {
		t.Fatalf("result[0] type = %T, want string", result[0])
	}
	if _, ok := result[1].(string); !ok {
		t.Fatalf("result[1] type = %T, want string", result[1])
	}
	if _, ok := result[2].(bool); !ok {
		t.Fatalf("result[2] type = %T, want bool", result[2])
	}

	if result[0] != "text" || result[1] != "another" || result[2] != true {
		t.Fatalf("result = %#v, want [text another true]", result)
	}
}

func TestAnyTypeErrorHandlingReferencingCollectionElements(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)
	visitorContext := newExpressionVisitorContext(t)

	mapExpr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseExpression(t, `{"string": "text", "string2": "another", "boolean": true, "array": ["a", "b", "c"], "map": {"key": "value"}}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}

	resultAny, err := mapExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("mapExpr.Execute() error = %v", err)
	}

	requireMapLen(t, resultAny, 5)
	stringValue := mapValue(t, resultAny, "string")
	if _, ok := stringValue.(string); !ok {
		t.Fatalf("result[\"string\"] type = %T, want string", stringValue)
	}
	stringValue2 := mapValue(t, resultAny, "string2")
	if _, ok := stringValue2.(string); !ok {
		t.Fatalf("result[\"string2\"] type = %T, want string", stringValue2)
	}
	booleanValue := mapValue(t, resultAny, "boolean")
	if _, ok := booleanValue.(bool); !ok {
		t.Fatalf("result[\"boolean\"] type = %T, want bool", booleanValue)
	}
	arrayValue := mapValue(t, resultAny, "array")
	if reflect.ValueOf(arrayValue).Kind() != reflect.Slice {
		t.Fatalf("result[\"array\"] type = %T, want slice", arrayValue)
	}
	mapInnerValue := mapValue(t, resultAny, "map")
	if reflect.ValueOf(mapInnerValue).Kind() != reflect.Map {
		t.Fatalf("result[\"map\"] type = %T, want map", mapInnerValue)
	}

	array := sequenceAsSlice(t, arrayValue)
	if len(array) != 3 || array[0] != "a" {
		t.Fatalf("array = %#v, want len 3 and first element a", array)
	}

	requireMapLen(t, mapInnerValue, 1)
	requireMapValue(t, mapInnerValue, "key", "value")
}

func TestAnyTypeErrorHandlingCastingBetweenCollectionTypes(t *testing.T) {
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
	result := sequenceAsSlice(t, resultAny)
	if len(result) != 2 || result[0] != "a" || result[1] != "b" {
		t.Fatalf("result = %#v, want [a b]", result)
	}

	if _, err := stringArray.AsType(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.STRING_TYPE)); err == nil {
		t.Fatal("stringArray.AsType(map[string]string) error = nil, want UnexpectedExpressionTypeException")
	} else if _, ok := err.(*pmlexception.UnexpectedExpressionTypeException); !ok {
		t.Fatalf("stringArray.AsType(map[string]string) error = %T, want *UnexpectedExpressionTypeException", err)
	}
}

func TestAnyTypeErrorHandlingObjectTypeInTypedContext(t *testing.T) {
	_, executionContext := newAnyTypeExecutionContext(t)

	entries := map[expression.Expression]expression.Expression{
		literal.NewStringLiteralExpression("string"):  literal.NewStringLiteralExpression("value"),
		literal.NewStringLiteralExpression("boolean"): literal.NewBoolLiteralExpression(true),
	}
	mapExpr := literal.NewMapLiteralExpression(entries, typepkg.STRING_TYPE, typepkg.ANY_TYPE)

	resultAny, err := mapExpr.Execute(executionContext, executionContext.PAP())
	if err != nil {
		t.Fatalf("mapExpr.Execute() error = %v", err)
	}

	stringValue := mapValue(t, resultAny, "string")
	boolValue := mapValue(t, resultAny, "boolean")

	if stringValue != "value" {
		t.Fatalf("stringValue = %#v, want %q", stringValue, "value")
	}
	if boolValue != true {
		t.Fatalf("boolValue = %#v, want %v", boolValue, true)
	}
}

func newAnyTypeExecutionContext(t *testing.T) (*coremempap.MemoryPAP, *pmlcontext.ExecutionContext) {
	t.Helper()

	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	executionContext, err := pmlcontext.NewExecutionContext(policyctx.UserNodeByID(0), pap.PAP)
	if err != nil {
		t.Fatalf("NewExecutionContext() error = %v", err)
	}
	return pap, executionContext
}

func newExpressionVisitorContextWithVar(t *testing.T, name string, typ typepkg.Type) *pmlcontext.VisitorContext {
	t.Helper()
	visitorCtx := newExpressionVisitorContext(t)
	if err := visitorCtx.Scope().AddVariable(name, compiler.NewVariable(name, typ, false)); err != nil {
		t.Fatalf("AddVariable(%s) error = %v", name, err)
	}
	return visitorCtx
}

func sequenceAsSlice(t *testing.T, value any) []any {
	t.Helper()

	rv := reflect.ValueOf(value)
	if !rv.IsValid() || (rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array) {
		t.Fatalf("value type = %T, want slice/array", value)
	}
	out := make([]any, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		out[i] = rv.Index(i).Interface()
	}
	return out
}

func requireMapLen(t *testing.T, m any, want int) {
	t.Helper()
	value := reflect.ValueOf(m)
	if !value.IsValid() || value.Kind() != reflect.Map {
		t.Fatalf("map type = %T, want map", m)
	}
	if value.Len() != want {
		t.Fatalf("len(map) = %d, want %d", value.Len(), want)
	}
}

func requireMapValue(t *testing.T, m any, key any, want any) {
	t.Helper()
	if got := mapValue(t, m, key); !reflect.DeepEqual(got, want) {
		t.Fatalf("map[%#v] = %#v, want %#v", key, got, want)
	}
}

func mapValue(t *testing.T, m any, key any) any {
	t.Helper()
	value := reflect.ValueOf(m)
	if !value.IsValid() || value.Kind() != reflect.Map {
		t.Fatalf("map type = %T, want map", m)
	}
	for _, existingKey := range value.MapKeys() {
		if reflect.DeepEqual(existingKey.Interface(), key) {
			return value.MapIndex(existingKey).Interface()
		}
	}
	t.Fatalf("map missing key %#v in %#v", key, m)
	return nil
}

package literal_test

import (
	"reflect"
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	visitorpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func TestMixedCollectionsMixedArrayCreation(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	elements := []expression.Expression{
		literal.NewStringLiteralExpression("text"),
		literal.NewStringLiteralExpression("second"),
		literal.NewBoolLiteralExpression(true),
	}

	array := literal.NewArrayLiteralExpression(elements, typepkg.ANY_TYPE)
	if !array.Type().Equals(typepkg.ListOf(typepkg.ANY_TYPE)) {
		t.Fatalf("Type() = %s, want %s", array.Type().Name(), typepkg.ListOf(typepkg.ANY_TYPE).Name())
	}

	resultAny, err := array.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireSequence(t, resultAny, "text", "second", true)
}

func TestMixedCollectionsMixedArrayFromPML(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `["text", "second", true]`), typepkg.ListOf(typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if _, ok := actual.(literal.ArrayLiteralExpression); !ok {
		t.Fatalf("expression type = %T, want ArrayLiteralExpression", actual)
	}
	if !actual.Type().Equals(typepkg.ListOf(typepkg.ANY_TYPE)) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.ListOf(typepkg.ANY_TYPE).Name())
	}

	resultAny, err := actual.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireSequence(t, resultAny, "text", "second", true)
}

func TestMixedCollectionsMixedMapCreation(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	entries := map[expression.Expression]expression.Expression{
		literal.NewStringLiteralExpression("string"):  literal.NewStringLiteralExpression("value"),
		literal.NewStringLiteralExpression("string2"): literal.NewStringLiteralExpression("value2"),
		literal.NewStringLiteralExpression("boolean"): literal.NewBoolLiteralExpression(true),
	}

	mapLiteral := literal.NewMapLiteralExpression(entries, typepkg.STRING_TYPE, typepkg.ANY_TYPE)
	if !mapLiteral.Type().Equals(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE)) {
		t.Fatalf("Type() = %s, want %s", mapLiteral.Type().Name(), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE).Name())
	}

	resultAny, err := mapLiteral.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireMapLen(t, resultAny, 3)
	requireMapValue(t, resultAny, "string", "value")
	requireMapValue(t, resultAny, "string2", "value2")
	requireMapValue(t, resultAny, "boolean", true)
}

func TestMixedCollectionsMixedMapFromPML(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `{"string": "value", "string2": "value2", "boolean": true}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if _, ok := actual.(literal.MapLiteralExpression); !ok {
		t.Fatalf("expression type = %T, want MapLiteralExpression", actual)
	}
	if !actual.Type().Equals(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE)) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE).Name())
	}

	resultAny, err := actual.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireMapLen(t, resultAny, 3)
	requireMapValue(t, resultAny, "string", "value")
	requireMapValue(t, resultAny, "string2", "value2")
	requireMapValue(t, resultAny, "boolean", true)
}

func TestMixedCollectionsMixedMapKeysFromPML(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `{"string_key": "value1", "string_key2": "value2", true: "value3"}`), typepkg.MapOf(typepkg.ANY_TYPE, typepkg.STRING_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if _, ok := actual.(literal.MapLiteralExpression); !ok {
		t.Fatalf("expression type = %T, want MapLiteralExpression", actual)
	}
	if !actual.Type().Equals(typepkg.MapOf(typepkg.ANY_TYPE, typepkg.STRING_TYPE)) {
		t.Fatalf("Type() = %s, want %s", actual.Type().Name(), typepkg.MapOf(typepkg.ANY_TYPE, typepkg.STRING_TYPE).Name())
	}

	resultAny, err := actual.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireMapLen(t, resultAny, 3)
	requireMapValue(t, resultAny, "string_key", "value1")
	requireMapValue(t, resultAny, "string_key2", "value2")
	requireMapValue(t, resultAny, true, "value3")
}

func TestMixedCollectionsNestedMixedCollections(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `{"array": ["string", "second", true], "map": {"key1": "value1", "key2": "value2"}, "nested": [{"inner_key": "inner_value"}, ["a", "b", "c"]]}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}
	if _, ok := actual.(literal.MapLiteralExpression); !ok {
		t.Fatalf("expression type = %T, want MapLiteralExpression", actual)
	}

	resultAny, err := actual.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	requireMapLen(t, resultAny, 3)
	array := mapValue(t, resultAny, "array")
	requireSequence(t, array, "string", "second", true)

	nestedMap := mapValue(t, resultAny, "map")
	requireMapLen(t, nestedMap, 2)
	requireMapValue(t, nestedMap, "key1", "value1")
	requireMapValue(t, nestedMap, "key2", "value2")

	nested := mapValue(t, resultAny, "nested")
	requireSequenceLen(t, nested, 2)
	innerMap := sequenceValue(t, nested, 0)
	requireMapLen(t, innerMap, 1)
	requireMapValue(t, innerMap, "inner_key", "inner_value")
	innerArray := sequenceValue(t, nested, 1)
	requireSequence(t, innerArray, "a", "b", "c")
}

func TestMixedCollectionsDeeplyNestedStructure(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	visitorContext := newLiteralVisitorContext(t)
	actual, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `{"level1": {"level2": {"level3": {"array": ["one", "two", true], "map": {"key": "value"}}}}}`), typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected() error = %v", err)
	}
	if got := len(visitorContext.ErrorLog().Errors()); got != 0 {
		t.Fatalf("error count = %d, want 0", got)
	}

	level1 := mustExecuteMapAny(t, actual, executionContext, pap.PAP)
	level2 := mapValue(t, level1, "level1")
	level3 := mapValue(t, level2, "level2")
	content := mapValue(t, level3, "level3")

	array := mapValue(t, content, "array")
	requireSequence(t, array, "one", "two", true)

	m := mapValue(t, content, "map")
	requireMapLen(t, m, 1)
	requireMapValue(t, m, "key", "value")
}

func TestMixedCollectionsEmptyCollections(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	visitorContext := newLiteralVisitorContext(t)
	arrayExpr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `[]`), typepkg.ListOf(typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected([]) error = %v", err)
	}
	arrayResultAny, err := arrayExpr.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute([]) error = %v", err)
	}
	requireSequenceLen(t, arrayResultAny, 0)

	visitorContext = newLiteralVisitorContext(t)
	mapExpr, err := visitorpkg.CompileExpressionExpected(visitorContext, parseLiteralExpression(t, `{}`), typepkg.MapOf(typepkg.ANY_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("CompileExpressionExpected({}) error = %v", err)
	}
	mapResultAny, err := mapExpr.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute({}) error = %v", err)
	}
	requireMapLen(t, mapResultAny, 0)
}

func TestMixedCollectionsCollectionTypeCasting(t *testing.T) {
	pap, executionContext := newMixedCollectionsExecutionContext(t)

	stringElements := []expression.Expression{
		literal.NewStringLiteralExpression("a"),
		literal.NewStringLiteralExpression("b"),
		literal.NewStringLiteralExpression("c"),
	}

	stringArray := literal.NewArrayLiteralExpression(stringElements, typepkg.STRING_TYPE)
	objectArray, err := stringArray.AsType(typepkg.ListOf(typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("AsType(list<any>) error = %v", err)
	}
	arrayResultAny, err := objectArray.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute(array) error = %v", err)
	}
	requireSequence(t, arrayResultAny, "a", "b", "c")

	stringEntries := map[expression.Expression]expression.Expression{
		literal.NewStringLiteralExpression("key1"): literal.NewStringLiteralExpression("value1"),
		literal.NewStringLiteralExpression("key2"): literal.NewStringLiteralExpression("value2"),
	}

	stringMap := literal.NewMapLiteralExpression(stringEntries, typepkg.STRING_TYPE, typepkg.STRING_TYPE)
	objectMap, err := stringMap.AsType(typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	if err != nil {
		t.Fatalf("AsType(map<string, any>) error = %v", err)
	}
	mapResultAny, err := objectMap.Execute(executionContext, pap.PAP)
	if err != nil {
		t.Fatalf("Execute(map) error = %v", err)
	}
	requireMapLen(t, mapResultAny, 2)
	requireMapValue(t, mapResultAny, "key1", "value1")
	requireMapValue(t, mapResultAny, "key2", "value2")
}

func newMixedCollectionsExecutionContext(t *testing.T) (*coremempap.MemoryPAP, *pmlcontext.ExecutionContext) {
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

func mustExecuteMapAny(t *testing.T, expr expression.Expression, executionContext *pmlcontext.ExecutionContext, runtime pap.Runtime) any {
	t.Helper()

	resultAny, err := expr.Execute(executionContext, runtime)
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	return resultAny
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

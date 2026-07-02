package typepkg

import "testing"

func TestListTypeCastNestedValues(t *testing.T) {
	value, err := ListOf(MapOf(STRING_TYPE, ANY_TYPE)).Cast([]map[string]any{
		{"name": "a"},
		{"name": "b"},
	})
	if err != nil {
		t.Fatalf("Cast() error = %v", err)
	}
	list, ok := value.([]any)
	if !ok {
		t.Fatalf("Cast() type = %T, want []any", value)
	}
	if len(list) != 2 {
		t.Fatalf("len(Cast()) = %d, want 2", len(list))
	}
	if _, ok := list[0].(map[any]any); !ok {
		t.Fatalf("list[0] type = %T, want map[any]any", list[0])
	}
}

func TestMapTypeCastNestedSliceValues(t *testing.T) {
	value, err := MapOf(STRING_TYPE, ListOf(STRING_TYPE)).Cast(map[string][]string{
		"a": {"read", "write"},
	})
	if err != nil {
		t.Fatalf("Cast() error = %v", err)
	}
	m, ok := value.(map[any]any)
	if !ok {
		t.Fatalf("Cast() type = %T, want map[any]any", value)
	}
	got, ok := m["a"].([]any)
	if !ok {
		t.Fatalf("m[\"a\"] type = %T, want []any", m["a"])
	}
	if len(got) != 2 || got[0] != "read" || got[1] != "write" {
		t.Fatalf("m[\"a\"] = %#v, want [read write]", got)
	}
}

func TestResolveTypeOfObjectNestedCollections(t *testing.T) {
	if got := ResolveTypeOfObject([]map[string]any{{"name": "a"}}); !got.Equals(ListOf(MapOf(STRING_TYPE, ANY_TYPE))) {
		t.Fatalf("ResolveTypeOfObject(list of maps) = %s", got.Name())
	}
	if got := ResolveTypeOfObject(map[string][]string{"a": {"read"}}); !got.Equals(MapOf(STRING_TYPE, ListOf(STRING_TYPE))) {
		t.Fatalf("ResolveTypeOfObject(map of string lists) = %s", got.Name())
	}
}

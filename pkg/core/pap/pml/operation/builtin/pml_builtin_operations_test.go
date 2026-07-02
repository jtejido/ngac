package builtin

import "testing"

func TestBuiltinOperationsRegistry(t *testing.T) {
	ops := BuiltinOperations()
	if len(ops) != 27 {
		t.Fatalf("len(BuiltinOperations()) = %d, want 27", len(ops))
	}
	for _, name := range []string{
		"contains",
		"get_node",
		"node_exists",
		"search",
		"self_compute_privileges",
	} {
		if !IsBuiltinOperation(name) {
			t.Fatalf("IsBuiltinOperation(%q) = false, want true", name)
		}
		if _, ok := ops[name]; !ok {
			t.Fatalf("BuiltinOperations()[%q] missing", name)
		}
	}
	if IsBuiltinOperation("not_builtin") {
		t.Fatal("IsBuiltinOperation(\"not_builtin\") = true, want false")
	}
}

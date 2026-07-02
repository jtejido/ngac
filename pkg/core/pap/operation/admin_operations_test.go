package operation_test

import (
	"reflect"
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	obligationop "github.com/jtejido/ngac/pkg/core/pap/operation/obligation"
	operationop "github.com/jtejido/ngac/pkg/core/pap/operation/operation"
	prohibitionop "github.com/jtejido/ngac/pkg/core/pap/operation/prohibition"
)

func TestAdminOperations(t *testing.T) {
	t.Run("registryContains19Operations", func(t *testing.T) {
		if got := len(operation.ADMIN_OPERATIONS); got != 19 {
			t.Fatalf("expected 19 operations, got %d", got)
		}
	})

	t.Run("isAdminOperationReturnsTrueForAllRegisteredOps", func(t *testing.T) {
		expectedNames := []string{
			"assign", "associate", "create_object_attribute", "create_object",
			"create_policy_class", "create_user_attribute", "create_user",
			"deassign", "delete_node", "dissociate", "set_node_properties",
			"create_obligation", "delete_obligation",
			"set_resource_access_rights", "create_operation", "delete_operation",
			"create_node_prohibition", "create_process_prohibition", "delete_prohibition",
		}

		for _, name := range expectedNames {
			if !operation.IsAdminOperation(name) {
				t.Fatalf("expected isAdminOperation to return true for %q", name)
			}
		}
	})

	t.Run("isAdminOperationReturnsFalseForUnknown", func(t *testing.T) {
		if operation.IsAdminOperation("nonexistent") {
			t.Fatal("expected nonexistent to be absent")
		}
		if operation.IsAdminOperation("") {
			t.Fatal("expected empty name to be absent")
		}
	})

	t.Run("getReturnsCorrectConcreteTypes", func(t *testing.T) {
		tests := []struct {
			name string
			want any
		}{
			{name: "assign", want: graphop.NewAssignOp()},
			{name: "deassign", want: graphop.NewDeassignOp()},
			{name: "associate", want: graphop.NewAssociateOp()},
			{name: "dissociate", want: graphop.NewDissociateOp()},
			{name: "create_object_attribute", want: graphop.NewCreateObjectAttributeOp()},
			{name: "create_object", want: graphop.NewCreateObjectOp()},
			{name: "create_user_attribute", want: graphop.NewCreateUserAttributeOp()},
			{name: "create_user", want: graphop.NewCreateUserOp()},
			{name: "create_policy_class", want: graphop.NewCreatePolicyClassOp()},
			{name: "delete_node", want: graphop.NewDeleteNodeOp()},
			{name: "set_node_properties", want: graphop.NewSetNodePropertiesOp()},
			{name: "create_obligation", want: obligationop.NewCreateObligationOp()},
			{name: "delete_obligation", want: obligationop.NewDeleteObligationOp()},
			{name: "create_node_prohibition", want: prohibitionop.NewCreateNodeProhibitionOp()},
			{name: "create_process_prohibition", want: prohibitionop.NewCreateProcessProhibitionOp()},
			{name: "delete_prohibition", want: prohibitionop.NewDeleteProhibitionOp()},
			{name: "create_operation", want: operationop.NewCreateOperationOp()},
			{name: "delete_operation", want: operationop.NewDeleteOperationOp()},
			{name: "set_resource_access_rights", want: operationop.NewSetResourceAccessRightsOp()},
		}

		for _, tt := range tests {
			got, err := operation.GetAdminOperation(tt.name)
			if err != nil {
				t.Fatalf("GetAdminOperation(%q) error = %v", tt.name, err)
			}
			if reflect.TypeOf(got) != reflect.TypeOf(tt.want) {
				t.Fatalf("GetAdminOperation(%q) type = %T, want %T", tt.name, got, tt.want)
			}
		}
	})

	t.Run("getThrowsForNonexistentOperation", func(t *testing.T) {
		_, err := operation.GetAdminOperation("nonexistent")
		if err == nil {
			t.Fatal("expected error for nonexistent operation")
		}
		if _, ok := err.(*exception.AdminOperationDoesNotExistException); !ok {
			t.Fatalf("expected AdminOperationDoesNotExistException, got %T", err)
		}
	})
}

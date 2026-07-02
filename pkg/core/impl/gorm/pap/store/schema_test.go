package store

import (
	"reflect"
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/obligation"
)

func TestSchemaTableNames(t *testing.T) {
	tests := map[string]string{
		"NodeRecord":                 NodeRecord{}.TableName(),
		"AssignmentRecord":           AssignmentRecord{}.TableName(),
		"AssociationRecord":          AssociationRecord{}.TableName(),
		"ProhibitionRecord":          ProhibitionRecord{}.TableName(),
		"ObligationRecord":           ObligationRecord{}.TableName(),
		"OperationRecord":            OperationRecord{}.TableName(),
		"ResourceAccessRightsRecord": ResourceAccessRightsRecord{}.TableName(),
	}

	expected := map[string]string{
		"NodeRecord":                 "pm_nodes",
		"AssignmentRecord":           "pm_assignments",
		"AssociationRecord":          "pm_associations",
		"ProhibitionRecord":          "pm_prohibitions",
		"ObligationRecord":           "pm_obligations",
		"OperationRecord":            "pm_operations",
		"ResourceAccessRightsRecord": "pm_resource_access_rights",
	}

	for name, got := range tests {
		if want := expected[name]; got != want {
			t.Fatalf("%s TableName() = %q, want %q", name, got, want)
		}
	}
}

func TestUnsupportedArtifactCodec(t *testing.T) {
	codec := NewUnsupportedArtifactCodec[string]("operation")

	if codec.Format() != "unsupported" {
		t.Fatalf("Format() = %q, want unsupported", codec.Format())
	}

	if _, err := codec.Encode("x"); err == nil {
		t.Fatal("Encode() error = nil, want error")
	}

	if _, err := codec.Decode("x"); err == nil {
		t.Fatal("Decode() error = nil, want error")
	}
}

func TestRuntimeRegistryCodecs(t *testing.T) {
	opCodec := NewRuntimeOperationCodec()
	opKey, err := opCodec.Encode("value")
	if err != nil {
		t.Fatalf("Encode(operation) error = %v", err)
	}
	if got, err := opCodec.Decode(opKey); err != nil {
		t.Fatalf("Decode(operation) error = %v", err)
	} else if got != "value" {
		t.Fatalf("Decode(operation) = %#v, want %#v", got, "value")
	}

	oblCodec := NewRuntimeObligationCodec()
	value := obligation.Obligation{}
	oblKey, err := oblCodec.Encode(value)
	if err != nil {
		t.Fatalf("Encode(obligation) error = %v", err)
	}
	if got, err := oblCodec.Decode(oblKey); err != nil {
		t.Fatalf("Decode(obligation) error = %v", err)
	} else if !reflect.DeepEqual(got, value) {
		t.Fatalf("Decode(obligation) = %#v, want %#v", got, value)
	}
}

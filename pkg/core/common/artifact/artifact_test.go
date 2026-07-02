package artifact

import (
	"reflect"
	"testing"
)

type namedSample struct {
	Name string `json:"name"`
}

func (n *namedSample) Neo4jTypeName() string {
	return "example.NamedSample"
}

func TestRuntimeRegistryCodec(t *testing.T) {
	codec := NewRuntimeRegistryCodec[string]("operation", "op")

	key, err := codec.Encode("value")
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if got := codec.Format(); got != "runtime-registry" {
		t.Fatalf("Format() = %q, want runtime-registry", got)
	}

	value, err := codec.Decode(key)
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if value != "value" {
		t.Fatalf("Decode() = %q, want value", value)
	}
}

func TestSerializeDeserialize(t *testing.T) {
	input := &namedSample{Name: "test"}

	encoded, err := Serialize(input)
	if err != nil {
		t.Fatalf("Serialize() error = %v", err)
	}

	value, err := Deserialize(encoded, ConstructorResolver{
		"example.NamedSample": func() any {
			return &namedSample{}
		},
	})
	if err != nil {
		t.Fatalf("Deserialize() error = %v", err)
	}
	if reflect.TypeOf(value) != reflect.TypeOf(input) {
		t.Fatalf("Deserialize() type = %v, want %v", reflect.TypeOf(value), reflect.TypeOf(input))
	}
	if got := value.(*namedSample).Name; got != "test" {
		t.Fatalf("Deserialize().Name = %q, want test", got)
	}
}

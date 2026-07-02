package store

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"plugin"
	"reflect"
	"strings"
	"testing"
)

func TestDeserializeWithDifferentClassLoaders(t *testing.T) {
	tmpDir := t.TempDir()
	pluginSource := `package main

	type Foo struct {
		Name string ` + "`json:\"name\"`" + `
	}

	func (f *Foo) Neo4jTypeName() string {
		return "example.Foo"
	}

	func (f *Foo) GetName() string {
		return f.Name
	}

	func MakeFoo(name string) any {
		return &Foo{Name: name}
	}

	var TypeConstructors = map[string]func() any{
		"example.Foo": func() any {
			return &Foo{}
		},
	}
`

	sourcePath := filepath.Join(tmpDir, "foo.go")
	pluginPath := filepath.Join(tmpDir, "foo.so")
	if err := os.WriteFile(sourcePath, []byte(pluginSource), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	cmd := exec.Command("go", "build", "-buildmode=plugin", "-o", pluginPath, sourcePath)
	cmd.Dir = tmpDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build -buildmode=plugin error = %v, output = %s", err, string(output))
	}

	loadedPlugin, err := plugin.Open(pluginPath)
	if err != nil {
		t.Fatalf("plugin.Open() error = %v", err)
	}

	makeFooSymbol, err := loadedPlugin.Lookup("MakeFoo")
	if err != nil {
		t.Fatalf("Lookup(MakeFoo) error = %v", err)
	}
	makeFoo, ok := makeFooSymbol.(func(string) any)
	if !ok {
		t.Fatalf("Lookup(MakeFoo) type = %T, want func(string) any", makeFooSymbol)
	}

	fooInstance := makeFoo("test")
	encoded, err := Serialize(fooInstance)
	if err != nil {
		t.Fatalf("Serialize() error = %v", err)
	}

	if _, err := Deserialize(encoded, ConstructorResolver{}); err == nil {
		t.Fatal("Deserialize() with wrong resolver error = nil, want error")
	} else if !containsClassNotFoundEquivalent(err) {
		t.Fatalf("Deserialize() wrong resolver error = %v, want type lookup failure", err)
	}

	constructorsSymbol, err := loadedPlugin.Lookup("TypeConstructors")
	if err != nil {
		t.Fatalf("Lookup(TypeConstructors) error = %v", err)
	}
	constructorsPtr, ok := constructorsSymbol.(*map[string]func() any)
	if !ok {
		t.Fatalf("Lookup(TypeConstructors) type = %T, want *map[string]func() any", constructorsSymbol)
	}

	obj, err := Deserialize(encoded, ConstructorResolver(*constructorsPtr))
	if err != nil {
		t.Fatalf("Deserialize() with correct resolver error = %v", err)
	}
	if obj == nil {
		t.Fatal("Deserialize() object = nil, want non-nil")
	}

	if reflect.TypeOf(obj) != reflect.TypeOf(fooInstance) {
		t.Fatalf("Deserialize() type = %v, want %v", reflect.TypeOf(obj), reflect.TypeOf(fooInstance))
	}

	getName := reflect.ValueOf(obj).MethodByName("GetName")
	if !getName.IsValid() {
		t.Fatal("MethodByName(GetName) invalid")
	}
	results := getName.Call(nil)
	if len(results) != 1 {
		t.Fatalf("GetName() results = %d, want 1", len(results))
	}
	if got := results[0].Interface(); got != "test" {
		t.Fatalf("GetName() = %v, want test", got)
	}
}

func containsClassNotFoundEquivalent(err error) bool {
	return err != nil && strings.Contains(fmt.Sprint(err), "not registered")
}

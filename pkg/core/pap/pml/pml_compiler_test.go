package pml

import (
	"strings"
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
)

func TestPMLCompilerCompileBasicStatements(t *testing.T) {
	memoryPAP, err := coremempap.New()
	if err != nil {
		t.Fatalf("new memory pap: %v", err)
	}

	input := `
x := "start"
if true {
    x = "middle"
} else {
    x = "end"
}
foreach item in ["a", "b"] {
    x = item
}
`

	compiled, err := NewPMLCompiler().CompilePML(memoryPAP.PAP, input)
	if err != nil {
		t.Fatalf("CompilePML() error = %v", err)
	}

	if len(compiled) != 3 {
		t.Fatalf("CompilePML() statement count = %d, want 3", len(compiled))
	}

	if _, ok := compiled[0].(basic.ShortDeclarationStatement); !ok {
		t.Fatalf("statement[0] type = %T, want basic.ShortDeclarationStatement", compiled[0])
	}
	if _, ok := compiled[1].(basic.IfStatement); !ok {
		t.Fatalf("statement[1] type = %T, want basic.IfStatement", compiled[1])
	}
	if _, ok := compiled[2].(*basic.ForeachStatement); !ok {
		t.Fatalf("statement[2] type = %T, want *basic.ForeachStatement", compiled[2])
	}
}

func TestPMLCompilerRejectsBreakOutsideForeach(t *testing.T) {
	memoryPAP, err := coremempap.New()
	if err != nil {
		t.Fatalf("new memory pap: %v", err)
	}

	_, err = NewPMLCompiler().CompilePML(memoryPAP.PAP, `break`)
	if err == nil {
		t.Fatal("CompilePML() error = nil, want break validation error")
	}
	if !strings.Contains(err.Error(), "break statement not in foreach") {
		t.Fatalf("CompilePML() error = %v, want break validation message", err)
	}
}

func TestPMLCompilerRejectsContinueOutsideForeach(t *testing.T) {
	memoryPAP, err := coremempap.New()
	if err != nil {
		t.Fatalf("new memory pap: %v", err)
	}

	_, err = NewPMLCompiler().CompilePML(memoryPAP.PAP, `continue`)
	if err == nil {
		t.Fatal("CompilePML() error = nil, want continue validation error")
	}
	if !strings.Contains(err.Error(), "continue statement not in foreach") {
		t.Fatalf("CompilePML() error = %v, want continue validation message", err)
	}
}

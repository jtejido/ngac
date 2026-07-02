package pattern

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	stmtop "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

func CompileTestCreateObligationStatement(papInstance *pap.PAP, input string) (stmtop.CreateObligationStatement, error) {
	compiled, err := pml.NewPMLCompiler().CompilePML(papInstance, input)
	if err != nil {
		return stmtop.CreateObligationStatement{}, err
	}
	if len(compiled) == 0 {
		return stmtop.CreateObligationStatement{}, fmt.Errorf("no compiled statements")
	}
	statementValue, ok := compiled[0].(stmtop.CreateObligationStatement)
	if !ok {
		return stmtop.CreateObligationStatement{}, fmt.Errorf("compiled statement type = %T, want CreateObligationStatement", compiled[0])
	}
	return statementValue, nil
}

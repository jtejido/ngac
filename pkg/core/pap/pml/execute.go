package pml

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

func Execute(p *pap.PAP, userCtx policyctx.UserContext, input string) (any, error) {
	compiled, err := NewPMLCompiler().CompilePML(p, input)
	if err != nil {
		return nil, err
	}

	execCtx, err := pmlcontext.NewExecutionContext(userCtx, p)
	if err != nil {
		return nil, err
	}

	stmtResult, err := execCtx.ExecuteStatements(compiled, arg.NewArgs())
	if err != nil {
		return nil, err
	}

	if ret, ok := stmtResult.(result.ReturnResult); ok {
		return ret.Value(), nil
	}

	return nil, nil
}

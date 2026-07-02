package basic

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type PMLStmtsFunctionOperation struct {
	*PMLFunctionOperation
	statements statement.PMLStatementBlock
}

func NewPMLStmtsFunctionOperation(name string, returnType typepkg.Type, formalParameters []param.FormalParameter, stmts statement.PMLStatementBlock) *PMLStmtsFunctionOperation {
	return &PMLStmtsFunctionOperation{
		PMLFunctionOperation: NewPMLFunctionOperation(name, returnType, formalParameters),
		statements:           stmts,
	}
}

func (o *PMLStmtsFunctionOperation) Statements() statement.PMLStatementBlock {
	return o.statements
}

func (o *PMLStmtsFunctionOperation) Execute(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
	_ = p
	_ = userCtx
	execCtx, ok := o.GetCtx().(*pmlcontext.ExecutionContext)
	if !ok || execCtx == nil {
		return nil, fmt.Errorf("execution context has not been set")
	}
	resultValue, err := execCtx.ExecuteRoutineStatements(o.statements.Statements(), args)
	if err != nil {
		return nil, err
	}
	return o.GetReturnType().Cast(resultValue)
}

func (o *PMLStmtsFunctionOperation) ToFormattedString(indentLevel int) string {
	return o.GetSignature().ToFormattedString(indentLevel) + o.statements.ToFormattedString(indentLevel)
}

func (o *PMLStmtsFunctionOperation) String() string {
	return o.ToFormattedString(0)
}

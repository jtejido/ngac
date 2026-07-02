package query

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type PMLStmtsQueryOperation struct {
	*PMLQueryOperation
	stmts statement.PMLStatementBlock
}

func NewPMLStmtsQueryOperation(name string, returnType typepkg.Type, formalParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability, stmts statement.PMLStatementBlock) *PMLStmtsQueryOperation {
	return &PMLStmtsQueryOperation{
		PMLQueryOperation: NewPMLQueryOperation(name, returnType, formalParameters, requiredCapabilities),
		stmts:             stmts,
	}
}

func NewPMLStmtsQueryOperationWithEvents(name string, returnType typepkg.Type, formalParameters, eventParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability, stmts statement.PMLStatementBlock) *PMLStmtsQueryOperation {
	return &PMLStmtsQueryOperation{
		PMLQueryOperation: NewPMLQueryOperationWithEvents(name, returnType, formalParameters, eventParameters, requiredCapabilities),
		stmts:             stmts,
	}
}

func (o *PMLStmtsQueryOperation) Execute(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
	_ = p
	_ = userCtx
	execCtx, ok := o.GetCtx().(*pmlcontext.ExecutionContext)
	if !ok || execCtx == nil {
		return nil, fmt.Errorf("execution context has not been set")
	}
	resultValue, err := execCtx.ExecuteOperationStatements(o.stmts.Statements(), args)
	if err != nil {
		return nil, err
	}
	return o.GetReturnType().Cast(resultValue)
}

func (o *PMLStmtsQueryOperation) ToFormattedString(indentLevel int) string {
	return o.GetSignature().ToFormattedString(indentLevel) + o.stmts.ToFormattedString(indentLevel)
}

func (o *PMLStmtsQueryOperation) String() string {
	return o.ToFormattedString(0)
}

package resource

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

type PMLStmtsResourceOperation struct {
	*PMLResourceOperation
	body statement.PMLStatementBlock
}

func NewPMLStmtsResourceOperation(name string, returnType typepkg.Type, formalParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability, body statement.PMLStatementBlock) *PMLStmtsResourceOperation {
	return &PMLStmtsResourceOperation{
		PMLResourceOperation: NewPMLResourceOperation(name, returnType, formalParameters, requiredCapabilities),
		body:                 body,
	}
}

func NewPMLStmtsResourceOperationWithEvents(name string, returnType typepkg.Type, formalParameters, eventParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability, body statement.PMLStatementBlock) *PMLStmtsResourceOperation {
	return &PMLStmtsResourceOperation{
		PMLResourceOperation: NewPMLResourceOperationWithEvents(name, returnType, formalParameters, eventParameters, requiredCapabilities),
		body:                 body,
	}
}

func (o *PMLStmtsResourceOperation) Execute(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
	_ = p
	_ = userCtx
	execCtx, ok := o.GetCtx().(*pmlcontext.ExecutionContext)
	if !ok || execCtx == nil {
		return nil, fmt.Errorf("execution context has not been set")
	}
	resultValue, err := execCtx.ExecuteOperationStatements(o.body.Statements(), args)
	if err != nil {
		return nil, err
	}
	return o.GetReturnType().Cast(resultValue)
}

func (o *PMLStmtsResourceOperation) ToFormattedString(indentLevel int) string {
	return o.GetSignature().ToFormattedString(indentLevel) + o.body.ToFormattedString(indentLevel)
}

func (o *PMLStmtsResourceOperation) String() string {
	return o.ToFormattedString(0)
}

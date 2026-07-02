package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type CreatePolicyClassStatement struct {
	OperationStatement
	name expression.Expression
}

func NewCreatePolicyClassStatement(name expression.Expression) CreatePolicyClassStatement {
	return CreatePolicyClassStatement{
		OperationStatement: NewOperationStatement(graphop.NewCreatePolicyClassOp()),
		name:               name,
	}
}

func (s CreatePolicyClassStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	nameValue, err := s.name.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}

	argsValue := arg.NewArgs().PutUnchecked(coreop.NameParam, nameValue)
	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s CreatePolicyClassStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "create PC " + s.name.String()
}

func (s CreatePolicyClassStatement) String() string {
	return s.ToFormattedString(0)
}

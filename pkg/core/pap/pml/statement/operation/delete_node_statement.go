package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type DeleteNodeStatement struct {
	DeleteStatement
}

func NewDeleteNodeStatement(nameExpression expression.Expression, ifExists bool) DeleteNodeStatement {
	return DeleteNodeStatement{
		DeleteStatement: newDeleteStatement(NewOperationStatement(graphop.NewDeleteNodeOp()), DeleteTypeNode, nameExpression, ifExists),
	}
}

func (s DeleteNodeStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	nameValue, err := s.nameExpression.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}

	name := nameValue.(string)
	exists, err := nodeExistsByName(papInstance, name)
	if err != nil {
		return nil, err
	}
	if !exists {
		return result.VoidResult{}, nil
	}

	return s.executeIfExists(execCtx, papInstance, nodeExistsByName, func() (any, error) {
		nodeID, err := resolveNodeIDByName(papInstance, name)
		if err != nil {
			return nil, err
		}
		argsValue := arg.NewArgs().PutUnchecked(graphop.DeleteNodeIDParam, nodeID)
		return s.ExecutePrepared(execCtx, papInstance, argsValue)
	})
}

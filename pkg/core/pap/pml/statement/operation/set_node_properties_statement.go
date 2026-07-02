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

type SetNodePropertiesStatement struct {
	OperationStatement
	nameExpr       expression.Expression
	propertiesExpr expression.Expression
}

func NewSetNodePropertiesStatement(nameExpr, propertiesExpr expression.Expression) SetNodePropertiesStatement {
	return SetNodePropertiesStatement{
		OperationStatement: NewOperationStatement(graphop.NewSetNodePropertiesOp()),
		nameExpr:           nameExpr,
		propertiesExpr:     propertiesExpr,
	}
}

func (s SetNodePropertiesStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	nameValue, err := s.nameExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	propertiesValue, err := s.propertiesExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}

	nodeID, err := resolveNodeIDByName(papInstance, nameValue.(string))
	if err != nil {
		return nil, err
	}

	argsValue := arg.NewArgs().
		PutUnchecked(graphop.SetNodePropsNodeIDParam, nodeID).
		PutUnchecked(coreop.PropertiesParam, propertiesValue)
	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s SetNodePropertiesStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "set properties of " + s.nameExpr.String() + " to " + s.propertiesExpr.String()
}

func (s SetNodePropertiesStatement) String() string {
	return s.ToFormattedString(0)
}

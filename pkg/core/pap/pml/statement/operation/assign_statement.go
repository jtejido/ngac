package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type AssignStatement struct {
	OperationStatement
	ascendant   expression.Expression
	descendants expression.Expression
}

func NewAssignStatement(ascendant, descendants expression.Expression) AssignStatement {
	return AssignStatement{
		OperationStatement: NewOperationStatement(graphop.NewAssignOp()),
		ascendant:          ascendant,
		descendants:        descendants,
	}
}

func (s AssignStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	ascendantValue, err := s.ascendant.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	descendantValue, err := s.descendants.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}

	ascendantID, err := resolveNodeIDByName(papInstance, ascendantValue.(string))
	if err != nil {
		return nil, err
	}
	descendantNames, err := stringSliceValue(descendantValue)
	if err != nil {
		return nil, err
	}
	descendantIDs, err := resolveNodeIDsByNameList(papInstance, descendantNames)
	if err != nil {
		return nil, err
	}

	argsValue := arg.NewArgs().
		PutUnchecked(graphop.AssignAscendantParam, ascendantID).
		PutUnchecked(graphop.AssignDescendantsParam, descendantIDs)
	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s AssignStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "assign " + s.ascendant.String() + " to " + s.descendants.String()
}

func (s AssignStatement) String() string {
	return s.ToFormattedString(0)
}

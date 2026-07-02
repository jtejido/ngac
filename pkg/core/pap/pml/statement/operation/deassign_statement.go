package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type DeassignStatement struct {
	OperationStatement
	ascendant   expression.Expression
	descendants expression.Expression
}

func NewDeassignStatement(ascendant, descendants expression.Expression) DeassignStatement {
	return DeassignStatement{
		OperationStatement: NewOperationStatement(graphop.NewDeassignOp()),
		ascendant:          ascendant,
		descendants:        descendants,
	}
}

func (s DeassignStatement) Execute(ctx any, papValue any) (any, error) {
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
		PutUnchecked(graphop.DeassignAscendantParam, ascendantID).
		PutUnchecked(graphop.DeassignDescendantsParam, descendantIDs)
	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s DeassignStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "deassign " + s.ascendant.String() + " from " + s.descendants.String()
}

func (s DeassignStatement) String() string {
	return s.ToFormattedString(0)
}

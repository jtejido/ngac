package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type AssociateStatement struct {
	OperationStatement
	ua           expression.Expression
	target       expression.Expression
	accessRights expression.Expression
}

func NewAssociateStatement(ua, target, accessRights expression.Expression) AssociateStatement {
	return AssociateStatement{
		OperationStatement: NewOperationStatement(graphop.NewAssociateOp()),
		ua:                 ua,
		target:             target,
		accessRights:       accessRights,
	}
}

func (s AssociateStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	uaValue, err := s.ua.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	targetValue, err := s.target.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	arsetValue, err := s.accessRights.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}

	arNames, err := stringSliceValue(arsetValue)
	if err != nil {
		return nil, err
	}
	resourceAccessRights, err := papInstance.Query().Operations().GetResourceAccessRights()
	if err != nil {
		return nil, err
	}
	if err := accessright.ValidateAccessRights(resourceAccessRights, arNames); err != nil {
		return nil, err
	}

	uaID, err := resolveNodeIDByName(papInstance, uaValue.(string))
	if err != nil {
		return nil, err
	}
	targetID, err := resolveNodeIDByName(papInstance, targetValue.(string))
	if err != nil {
		return nil, err
	}

	argsValue := arg.NewArgs().
		PutUnchecked(graphop.AssociateUAParam, uaID).
		PutUnchecked(graphop.AssociateTargetParam, targetID).
		PutUnchecked(coreop.ARSetParam, arNames)
	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s AssociateStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "associate " + s.ua.String() + " to " + s.target.String() + " with " + s.accessRights.String()
}

func (s AssociateStatement) String() string {
	return s.ToFormattedString(0)
}

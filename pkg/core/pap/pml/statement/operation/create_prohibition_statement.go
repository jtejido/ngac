package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	prohibitionop "github.com/jtejido/ngac/pkg/core/pap/operation/prohibition"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type CreateProhibitionStatement struct {
	OperationStatement
	nameExpr         expression.Expression
	nodeExpr         expression.Expression
	processExpr      expression.Expression
	accessRightsExpr expression.Expression
	inclusionSetExpr expression.Expression
	exclusionSetExpr expression.Expression
	isConjunctive    bool
}

func NewNodeProhibitionStatement(nameExpr, nodeExpr, accessRightsExpr, inclusionSetExpr, exclusionSetExpr expression.Expression, isConjunctive bool) CreateProhibitionStatement {
	return CreateProhibitionStatement{
		OperationStatement: NewOperationStatement(prohibitionop.NewCreateNodeProhibitionOp()),
		nameExpr:           nameExpr,
		nodeExpr:           nodeExpr,
		accessRightsExpr:   accessRightsExpr,
		inclusionSetExpr:   inclusionSetExpr,
		exclusionSetExpr:   exclusionSetExpr,
		isConjunctive:      isConjunctive,
	}
}

func NewProcessProhibitionStatement(nameExpr, nodeExpr, processExpr, accessRightsExpr, inclusionSetExpr, exclusionSetExpr expression.Expression, isConjunctive bool) CreateProhibitionStatement {
	return CreateProhibitionStatement{
		OperationStatement: NewOperationStatement(prohibitionop.NewCreateProcessProhibitionOp()),
		nameExpr:           nameExpr,
		nodeExpr:           nodeExpr,
		processExpr:        processExpr,
		accessRightsExpr:   accessRightsExpr,
		inclusionSetExpr:   inclusionSetExpr,
		exclusionSetExpr:   exclusionSetExpr,
		isConjunctive:      isConjunctive,
	}
}

func (s CreateProhibitionStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	nameValue, err := s.nameExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	nodeValue, err := s.nodeExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	accessRightsValue, err := s.accessRightsExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	inclusionSetValue, err := s.inclusionSetExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	exclusionSetValue, err := s.exclusionSetExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}

	nodeID, err := resolveNodeIDByName(papInstance, nodeValue.(string))
	if err != nil {
		return nil, err
	}
	inclusionNames, err := stringSliceValue(inclusionSetValue)
	if err != nil {
		return nil, err
	}
	inclusionIDs, err := resolveNodeIDsByNameList(papInstance, inclusionNames)
	if err != nil {
		return nil, err
	}
	exclusionNames, err := stringSliceValue(exclusionSetValue)
	if err != nil {
		return nil, err
	}
	exclusionIDs, err := resolveNodeIDsByNameList(papInstance, exclusionNames)
	if err != nil {
		return nil, err
	}
	resourceAccessRights, err := papInstance.Query().Operations().GetResourceAccessRights()
	if err != nil {
		return nil, err
	}
	accessRights, err := stringSliceValue(accessRightsValue)
	if err != nil {
		return nil, err
	}
	if err := accessright.ValidateAccessRights(resourceAccessRights, accessRights); err != nil {
		return nil, err
	}

	argsValue := arg.NewArgs().
		PutUnchecked(coreop.NameParam, nameValue).
		PutUnchecked(coreop.ARSetParam, accessRights).
		PutUnchecked(prohibitionop.InclusionSetParam, inclusionIDs).
		PutUnchecked(prohibitionop.ExclusionSetParam, exclusionIDs).
		PutUnchecked(prohibitionop.IsConjunctiveParam, s.isConjunctive)

	if s.processExpr == nil {
		argsValue = argsValue.PutUnchecked(prohibitionop.NodeIDParam, nodeID)
	} else {
		processValue, err := s.processExpr.Execute(execCtx, papInstance)
		if err != nil {
			return nil, err
		}
		argsValue = argsValue.
			PutUnchecked(prohibitionop.UserIDParam, nodeID).
			PutUnchecked(prohibitionop.ProcessParam, processValue)
	}

	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s CreateProhibitionStatement) ToFormattedString(indentLevel int) string {
	conjType := "disj"
	if s.isConjunctive {
		conjType = "conj"
	}
	entityType := "node"
	denyLine := statement.Indent(indentLevel) + "deny " + s.nodeExpr.String()
	if s.processExpr != nil {
		entityType = "process"
		denyLine += " process " + s.processExpr.String()
	}
	return statement.Indent(indentLevel) + "create " + conjType + " " + entityType + " prohibition " + s.nameExpr.String() + "\n" +
		denyLine + "\n" +
		statement.Indent(indentLevel) + "arset " + s.accessRightsExpr.String() + "\n" +
		statement.Indent(indentLevel) + "include " + s.inclusionSetExpr.String() + "\n" +
		statement.Indent(indentLevel) + "exclude " + s.exclusionSetExpr.String()
}

func (s CreateProhibitionStatement) String() string {
	return s.ToFormattedString(0)
}

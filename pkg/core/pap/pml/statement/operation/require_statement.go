package operation

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

type RequireStatement struct {
	arsExpr    expression.Expression
	targetExpr expression.Expression
}

func NewRequireStatement(arsExpr, targetExpr expression.Expression) RequireStatement {
	return RequireStatement{arsExpr: arsExpr, targetExpr: targetExpr}
}

func (s RequireStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	arsValue, err := s.arsExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	ars, err := stringSliceValue(arsValue)
	if err != nil {
		return nil, fmt.Errorf("require access-right expression returned %T: %w", arsValue, err)
	}

	resourceAccessRights, err := papInstance.Query().Operations().GetResourceAccessRights()
	if err != nil {
		return nil, err
	}
	if err := accessright.ValidateAccessRights(resourceAccessRights, ars); err != nil {
		return nil, err
	}

	targetValue, err := s.targetExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	targets, err := stringSliceValue(targetValue)
	if err != nil {
		return nil, fmt.Errorf("require target expression returned %T: %w", targetValue, err)
	}

	for _, target := range targets {
		node, err := papInstance.Query().Graph().GetNodeByName(target)
		if err != nil {
			return nil, err
		}
		targetCtx := policyctx.TargetNodeByID(node.GetID())
		privileges, err := papInstance.Query().Access().ComputePrivileges(execCtx.Author(), targetCtx)
		if err != nil {
			return nil, err
		}
		if !privileges.ContainsAll(ars) || (privileges.IsEmpty() && len(ars) == 0) {
			return nil, pdpunauth.ForTarget(papInstance.Query().Graph(), execCtx.Author(), targetCtx, privileges, ars)
		}
	}

	return result.VoidResult{}, nil
}

func (s RequireStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "require " + s.arsExpr.ToFormattedString(0) + " on " + s.targetExpr.ToFormattedString(0)
}

func (s RequireStatement) String() string {
	return s.ToFormattedString(0)
}

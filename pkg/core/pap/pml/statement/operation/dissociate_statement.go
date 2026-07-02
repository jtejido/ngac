package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type DissociateStatement struct {
	OperationStatement
	ua     expression.Expression
	target expression.Expression
}

func NewDissociateStatement(ua, target expression.Expression) DissociateStatement {
	return DissociateStatement{
		OperationStatement: NewOperationStatement(graphop.NewDissociateOp()),
		ua:                 ua,
		target:             target,
	}
}

func (s DissociateStatement) Execute(ctx any, papValue any) (any, error) {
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

	uaID, err := resolveNodeIDByName(papInstance, uaValue.(string))
	if err != nil {
		return nil, err
	}
	targetID, err := resolveNodeIDByName(papInstance, targetValue.(string))
	if err != nil {
		return nil, err
	}

	argsValue := arg.NewArgs().
		PutUnchecked(graphop.DissociateUAParam, uaID).
		PutUnchecked(graphop.DissociateTargetParam, targetID)
	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s DissociateStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "dissociate " + s.ua.String() + " from " + s.target.String()
}

func (s DissociateStatement) String() string {
	return s.ToFormattedString(0)
}

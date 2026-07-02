package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type DeleteType int

const (
	DeleteTypeNode DeleteType = iota
	DeleteTypeProhibition
	DeleteTypeObligation
	DeleteTypeOperation
)

type DeleteStatement struct {
	OperationStatement
	typ            DeleteType
	nameExpression expression.Expression
	ifExists       bool
}

func newDeleteStatement(op OperationStatement, typ DeleteType, nameExpression expression.Expression, ifExists bool) DeleteStatement {
	return DeleteStatement{
		OperationStatement: op,
		typ:                typ,
		nameExpression:     nameExpression,
		ifExists:           ifExists,
	}
}

func (s DeleteStatement) executeIfExists(ctx *pmlcontext.ExecutionContext, papInstance pap.Runtime, existsFn func(pap.Runtime, string) (bool, error), runDelete func() (any, error)) (any, error) {
	nameValue, err := s.nameExpression.Execute(ctx, papInstance)
	if err != nil {
		return nil, err
	}
	name := nameValue.(string)
	if s.ifExists {
		exists, err := existsFn(papInstance, name)
		if err != nil {
			return nil, err
		}
		if !exists {
			return result.VoidResult{}, nil
		}
	}
	return runDelete()
}

func (s DeleteStatement) ToFormattedString(indentLevel int) string {
	typeStr := ""
	switch s.typ {
	case DeleteTypeProhibition:
		typeStr = "prohibition"
	case DeleteTypeObligation:
		typeStr = "obligation"
	case DeleteTypeOperation:
		typeStr = "operation"
	default:
		typeStr = "node"
	}
	if s.ifExists {
		typeStr = "if exists " + typeStr
	}
	return statement.Indent(indentLevel) + "delete " + typeStr + " " + s.nameExpression.String()
}

func (s DeleteStatement) String() string {
	return s.ToFormattedString(0)
}

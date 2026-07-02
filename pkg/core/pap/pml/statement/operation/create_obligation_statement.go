package operation

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obresponse "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	obligationop "github.com/jtejido/ngac/pkg/core/pap/operation/obligation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type CreateObligationStatement struct {
	OperationStatement
	name         expression.Expression
	eventPattern obevent.EventPattern
	response     obresponse.ObligationResponse
}

func NewCreateObligationStatement(name expression.Expression, eventPattern obevent.EventPattern, response obresponse.ObligationResponse) CreateObligationStatement {
	return CreateObligationStatement{
		OperationStatement: NewOperationStatement(obligationop.NewCreateObligationOp()),
		name:               name,
		eventPattern:       eventPattern,
		response:           response,
	}
}

func (s CreateObligationStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	nameValue, err := s.name.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	authorIDs, err := execCtx.Author().ResolveNodeIDs(papInstance.Query().Graph())
	if err != nil {
		return nil, err
	}
	if len(authorIDs) == 0 {
		return nil, fmt.Errorf("execution author resolved to no nodes")
	}
	argsValue := arg.NewArgs().
		PutUnchecked(obligationop.AuthorParam, authorIDs[0]).
		PutUnchecked(obligationop.EventPatternParam, s.eventPattern).
		PutUnchecked(obligationop.ObligationResponseParam, s.response).
		PutUnchecked(coreop.NameParam, nameValue)
	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s CreateObligationStatement) EventPattern() obevent.EventPattern {
	return s.eventPattern
}

func (s CreateObligationStatement) Response() obresponse.ObligationResponse {
	return s.response
}

func (s CreateObligationStatement) Name() expression.Expression {
	return s.name
}

func (s CreateObligationStatement) ToFormattedString(indentLevel int) string {
	return "create obligation " + s.name.String() + "\n" +
		eventPatternToString(indentLevel, s.eventPattern) + "\n" +
		s.response.ToFormattedString(indentLevel)
}

func (s CreateObligationStatement) String() string {
	return s.ToFormattedString(0)
}

func eventPatternToString(indentLevel int, eventPattern obevent.EventPattern) string {
	return "when " + formatAnyStatementSerializable(eventPattern.SubjectPattern, indentLevel) + "\n" +
		"performs " + formatAnyStatementSerializable(eventPattern.OperationPattern, indentLevel)
}

func formatAnyStatementSerializable(value any, indentLevel int) string {
	switch typed := value.(type) {
	case interface{ ToFormattedString(int) string }:
		return typed.ToFormattedString(indentLevel)
	default:
		return fmt.Sprint(typed)
	}
}

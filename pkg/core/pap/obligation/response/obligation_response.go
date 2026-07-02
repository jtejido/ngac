package response

import (
	"fmt"
	"strings"

	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type ObligationResponse struct {
	EventContextVariable string
	Statements           []any
}

func NewObligationResponse(eventContextVariable string, statements []any) ObligationResponse {
	if statements == nil {
		statements = []any{}
	}
	return ObligationResponse{EventContextVariable: eventContextVariable, Statements: append([]any{}, statements...)}
}

func (r ObligationResponse) ToFormattedString(indentLevel int) string {
	var builder strings.Builder
	builder.WriteString("do (")
	builder.WriteString(r.EventContextVariable)
	builder.WriteString(") {\n")
	for _, stmtValue := range r.Statements {
		switch typed := stmtValue.(type) {
		case statement.PMLStatement:
			builder.WriteString(typed.ToFormattedString(indentLevel + 1))
		case interface{ ToFormattedString(int) string }:
			builder.WriteString(typed.ToFormattedString(indentLevel + 1))
		default:
			builder.WriteString(statement.Indent(indentLevel + 1))
			builder.WriteString(fmt.Sprint(typed))
		}
		builder.WriteByte('\n')
	}
	builder.WriteString(statement.Indent(indentLevel))
	builder.WriteByte('}')
	return builder.String()
}

func (r ObligationResponse) String() string {
	return r.ToFormattedString(0)
}

package statement

import (
	"fmt"
	"strings"

	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type statementExecutor interface {
	ExecuteStatements(stmts []PMLStatement, args arg.Args) (result.StatementResult, error)
}

type PMLStatementBlock struct {
	stmts []PMLStatement
}

func NewPMLStatementBlock(stmts ...PMLStatement) PMLStatementBlock {
	return PMLStatementBlock{stmts: append([]PMLStatement{}, stmts...)}
}

func NewPMLStatementBlockFromSlice(stmts []PMLStatement) PMLStatementBlock {
	return PMLStatementBlock{stmts: append([]PMLStatement{}, stmts...)}
}

func (b PMLStatementBlock) Statements() []PMLStatement {
	return append([]PMLStatement{}, b.stmts...)
}

func (b *PMLStatementBlock) SetStatements(stmts []PMLStatement) {
	b.stmts = append([]PMLStatement{}, stmts...)
}

func (b PMLStatementBlock) Execute(ctx any, pap any) (any, error) {
	executor, ok := ctx.(statementExecutor)
	if !ok {
		return nil, fmt.Errorf("statement context does not support statement execution")
	}
	return executor.ExecuteStatements(b.stmts, arg.NewArgs())
}

func (b PMLStatementBlock) ToFormattedString(indentLevel int) string {
	var builder strings.Builder
	builder.WriteString("{\n")
	for _, stmt := range b.stmts {
		builder.WriteString(stmt.ToFormattedString(indentLevel + 1))
		builder.WriteByte('\n')
	}
	builder.WriteString(Indent(indentLevel))
	builder.WriteByte('}')
	return builder.String()
}

func (b PMLStatementBlock) String() string {
	return b.ToFormattedString(0)
}

func (b PMLStatementBlock) IsEmpty() bool {
	return len(b.stmts) == 0
}

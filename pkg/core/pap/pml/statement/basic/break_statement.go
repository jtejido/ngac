package basic

import (
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type BreakStatement struct {
	BasicStatement
}

func (s BreakStatement) Execute(ctx any, pap any) (any, error) {
	return result.BreakResult{}, nil
}

func (s BreakStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "break"
}

func (s BreakStatement) String() string {
	return s.ToFormattedString(0)
}

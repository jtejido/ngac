package basic

import (
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type ContinueStatement struct {
	BasicStatement
}

func (s ContinueStatement) Execute(ctx any, pap any) (any, error) {
	return result.ContinueResult{}, nil
}

func (s ContinueStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "continue"
}

func (s ContinueStatement) String() string {
	return s.ToFormattedString(0)
}

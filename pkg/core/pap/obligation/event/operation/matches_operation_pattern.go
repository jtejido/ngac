package operation

import "github.com/jtejido/ngac/pkg/core/pap/pml/statement"

type MatchesOperationPattern struct {
	OperationPattern
	opName    string
	onPattern OnPattern
}

func NewMatchesOperationPattern(opName string) MatchesOperationPattern {
	return MatchesOperationPattern{
		opName:    opName,
		onPattern: NewOnPattern([]string{}, defaultTrueOnPatternFunction{}),
	}
}

func NewMatchesOperationPatternWithOnPattern(opName string, onPattern OnPattern) MatchesOperationPattern {
	return MatchesOperationPattern{opName: opName, onPattern: onPattern}
}

func (p MatchesOperationPattern) OpName() string {
	return p.opName
}

func (p MatchesOperationPattern) OnPattern() OnPattern {
	return p.onPattern
}

func (p MatchesOperationPattern) ToFormattedString(indentLevel int) string {
	return `"` + p.opName + `"` + p.onPattern.ToFormattedString(indentLevel)
}

func (p MatchesOperationPattern) String() string {
	return p.ToFormattedString(0)
}

type defaultTrueStatement struct{}

type defaultTrueOnPatternFunction struct{}

func (defaultTrueStatement) Execute(ctx any, pap any) (any, error) {
	_ = ctx
	_ = pap
	return nil, nil
}

func (defaultTrueStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "return true"
}

func (defaultTrueStatement) String() string {
	return "return true"
}

func (defaultTrueOnPatternFunction) Statements() statement.PMLStatementBlock {
	return statement.NewPMLStatementBlock(defaultTrueStatement{})
}

package operation

import (
	"strings"

	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type OnPatternFunction interface {
	Statements() statement.PMLStatementBlock
}

type OnPattern struct {
	patternArgs []string
	function    OnPatternFunction
}

func NewOnPattern(patternArgs []string, function OnPatternFunction) OnPattern {
	return OnPattern{
		patternArgs: append([]string{}, patternArgs...),
		function:    function,
	}
}

func (p OnPattern) PatternArgs() []string {
	return append([]string{}, p.patternArgs...)
}

func (p OnPattern) Function() OnPatternFunction {
	return p.function
}

func (p OnPattern) ToFormattedString(indentLevel int) string {
	block := "{}"
	if p.function != nil {
		block = p.function.Statements().ToFormattedString(indentLevel)
	}
	return " on (" + strings.Join(p.patternArgs, " ") + ") " + block
}

func (p OnPattern) String() string {
	return p.ToFormattedString(0)
}

package compiler

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
)

type Position struct {
	line  int
	start int
	end   int
}

func NewPositionFromParserRuleContext(ctx antlr.ParserRuleContext) Position {
	return Position{
		line:  ctx.GetStart().GetLine(),
		start: ctx.GetStart().GetStart(),
		end:   ctx.GetStop().GetStop(),
	}
}

func NewPosition(line, start, end int) Position {
	return Position{line: line, start: start, end: end}
}

func (p Position) Line() int  { return p.line }
func (p Position) Start() int { return p.start }
func (p Position) End() int   { return p.end }

func (p Position) String() string {
	return fmt.Sprintf("Position{line=%d, start=%d, end=%d}", p.line, p.start, p.end)
}

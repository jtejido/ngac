package pml

import (
	antlr4 "github.com/antlr4-go/antlr/v4"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
)

func ParseExpression(input string) pmlantlr.IExpressionContext {
	parser := newPMLParser(input)
	return parser.Expression()
}

func ParseStatement(input string) *pmlantlr.StatementContext {
	parser := newPMLParser(input)
	return parser.Statement().(*pmlantlr.StatementContext)
}

func ParsePML(input string) *pmlantlr.PmlContext {
	parser := newPMLParser(input)
	return parser.Pml().(*pmlantlr.PmlContext)
}

func ToStatementBlockCtx(input string) *pmlantlr.StatementBlockContext {
	parser := newPMLParser(input)
	return parser.StatementBlock().(*pmlantlr.StatementBlockContext)
}

func newPMLParser(input string) *pmlantlr.PMLParser {
	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	return pmlantlr.NewPMLParser(tokens)
}

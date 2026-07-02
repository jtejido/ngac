package error

import (
	"fmt"

	"github.com/antlr4-go/antlr/v4"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
)

type CompileError struct {
	position     compiler.Position
	errorMessage string
}

func NewCompileError(position compiler.Position, errorMessage string) CompileError {
	return CompileError{position: position, errorMessage: errorMessage}
}

func GetText(ctx antlr.ParserRuleContext) string {
	start := ctx.GetStart()
	stop := ctx.GetStop()
	if start == nil || stop == nil || start.GetInputStream() == nil {
		return ""
	}
	return start.GetInputStream().GetTextFromInterval(antlr.NewInterval(start.GetStart(), stop.GetStop()))
}

func FromParserRuleContext(ctx antlr.ParserRuleContext, message string) CompileError {
	return NewCompileError(compiler.NewPositionFromParserRuleContext(ctx), message)
}

func (e CompileError) Position() compiler.Position { return e.position }
func (e CompileError) ErrorMessage() string        { return e.errorMessage }

func (e CompileError) String() string {
	return fmt.Sprintf("CompileError{position=%s, errorMessage='%s'}", e.position.String(), e.errorMessage)
}

package error

import (
	"strings"

	"github.com/antlr4-go/antlr/v4"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
)

type ErrorLog struct {
	errors []CompileError
}

func NewErrorLog() *ErrorLog {
	return &ErrorLog{errors: []CompileError{}}
}

func (e *ErrorLog) AddError(ctx antlr.ParserRuleContext, message string) *ErrorLog {
	e.addError(FromParserRuleContext(ctx, message))
	return e
}

func (e *ErrorLog) AddErrorAt(line, charPos, end int, msg string) *ErrorLog {
	e.addError(NewCompileError(compiler.NewPosition(line, charPos, end), msg))
	return e
}

func (e *ErrorLog) AddErrors(errors []CompileError) {
	if errors == nil {
		return
	}
	e.errors = append(e.errors, errors...)
}

func (e *ErrorLog) addError(err CompileError) {
	for _, existing := range e.errors {
		if existing == err {
			return
		}
	}
	e.errors = append(e.errors, err)
}

func (e *ErrorLog) Errors() []CompileError {
	return append([]CompileError{}, e.errors...)
}

func (e *ErrorLog) String() string {
	var b strings.Builder
	b.WriteString("errors: \n")
	for _, err := range e.errors {
		b.WriteString(err.String())
		b.WriteByte('\n')
	}
	return b.String()
}

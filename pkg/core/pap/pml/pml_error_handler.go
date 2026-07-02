package pml

import (
	compilerpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"

	"github.com/antlr4-go/antlr/v4"
)

type PMLErrorHandler struct {
	*antlr.DefaultErrorListener
	errors []compilererror.CompileError
}

func NewPMLErrorHandler() *PMLErrorHandler {
	return &PMLErrorHandler{DefaultErrorListener: antlr.NewDefaultErrorListener(), errors: []compilererror.CompileError{}}
}

func (h *PMLErrorHandler) Errors() []compilererror.CompileError {
	if h == nil {
		return nil
	}
	return append([]compilererror.CompileError{}, h.errors...)
}

func (h *PMLErrorHandler) SyntaxError(_ antlr.Recognizer, _ any, line, charPositionInLine int, msg string, _ antlr.RecognitionException) {
	h.errors = append(h.errors, compilererror.NewCompileError(compilerpkg.NewPosition(line, charPositionInLine, 0), msg))
}

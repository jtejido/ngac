package exception

import (
	"github.com/antlr4-go/antlr/v4"
	coreexception "github.com/jtejido/ngac/pkg/core/common/exception"
	compilerpkg "github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
)

type PMLCompilationRuntimeException struct {
	*coreexception.PMRuntimeException
	errors []compilererror.CompileError
}

func NewPMLCompilationRuntimeExceptionFromContext(ctx antlr.ParserRuleContext, message string) *PMLCompilationRuntimeException {
	return &PMLCompilationRuntimeException{
		PMRuntimeException: coreexception.NewPMRuntimeException(message),
		errors:             []compilererror.CompileError{compilererror.FromParserRuleContext(ctx, message)},
	}
}

func NewPMLCompilationRuntimeException(message string) *PMLCompilationRuntimeException {
	return &PMLCompilationRuntimeException{
		PMRuntimeException: coreexception.NewPMRuntimeException(message),
		errors:             []compilererror.CompileError{compilererror.NewCompileError(compilerpkg.NewPosition(0, 0, 0), message)},
	}
}

func NewPMLCompilationRuntimeExceptionFromErrors(errors []compilererror.CompileError) *PMLCompilationRuntimeException {
	return &PMLCompilationRuntimeException{
		PMRuntimeException: coreexception.NewPMRuntimeException(formatCompileErrors(errors)),
		errors:             append([]compilererror.CompileError{}, errors...),
	}
}

func WrapPMLCompilationRuntimeException(err error) *PMLCompilationRuntimeException {
	return &PMLCompilationRuntimeException{PMRuntimeException: coreexception.WrapPMRuntimeException(err)}
}

func (e *PMLCompilationRuntimeException) Errors() []compilererror.CompileError {
	if e == nil {
		return nil
	}
	return append([]compilererror.CompileError{}, e.errors...)
}

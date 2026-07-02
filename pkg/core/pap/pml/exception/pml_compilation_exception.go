package exception

import (
	"strings"

	coreexception "github.com/jtejido/ngac/pkg/core/common/exception"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
)

type PMLCompilationException struct {
	*coreexception.PMException
	errors []compilererror.CompileError
}

func NewPMLCompilationExceptionFromErrorLog(errorLog *compilererror.ErrorLog) *PMLCompilationException {
	errors := errorLog.Errors()
	return &PMLCompilationException{
		PMException: coreexception.NewPMException(errorLog.String()),
		errors:      append([]compilererror.CompileError{}, errors...),
	}
}

func NewPMLCompilationException(errors []compilererror.CompileError) *PMLCompilationException {
	return &PMLCompilationException{
		PMException: coreexception.NewPMException(formatCompileErrors(errors)),
		errors:      append([]compilererror.CompileError{}, errors...),
	}
}

func NewPMLCompilationExceptionFromError(err compilererror.CompileError) *PMLCompilationException {
	return &PMLCompilationException{
		PMException: coreexception.NewPMException(err.ErrorMessage()),
		errors:      []compilererror.CompileError{err},
	}
}

func (e *PMLCompilationException) Errors() []compilererror.CompileError {
	if e == nil {
		return nil
	}
	return append([]compilererror.CompileError{}, e.errors...)
}

func (e *PMLCompilationException) Error() string {
	if e == nil {
		return ""
	}
	return formatCompileErrors(e.errors)
}

func formatCompileErrors(errors []compilererror.CompileError) string {
	var b strings.Builder
	for _, err := range errors {
		b.WriteString(err.String())
		b.WriteByte('\n')
	}
	return b.String()
}

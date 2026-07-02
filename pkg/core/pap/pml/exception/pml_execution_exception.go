package exception

import (
	"fmt"

	coreexception "github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type PMLExecutionException struct {
	*coreexception.PMException
}

func NewPMLExecutionException(stmt statement.PMLStatementSerializable, err error) *PMLExecutionException {
	return &PMLExecutionException{
		PMException: coreexception.WrapPMExceptionWithMessage(fmt.Sprintf("error executing: %s", stmt), err),
	}
}

func NewPMLExecutionExceptionWithMessage(msg string) *PMLExecutionException {
	return &PMLExecutionException{PMException: coreexception.NewPMException(msg)}
}

func WrapPMLExecutionException(err error) *PMLExecutionException {
	return &PMLExecutionException{PMException: coreexception.WrapPMException(err)}
}

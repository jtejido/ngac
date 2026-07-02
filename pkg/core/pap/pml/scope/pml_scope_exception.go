package scope

import coreexception "github.com/jtejido/ngac/pkg/core/common/exception"

type PMLScopeException struct {
	*coreexception.PMException
}

func NewPMLScopeException(message string) *PMLScopeException {
	return &PMLScopeException{PMException: coreexception.NewPMException(message)}
}

package exception

import (
	"fmt"

	coreexception "github.com/jtejido/ngac/pkg/core/common/exception"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmltype "github.com/jtejido/ngac/pkg/core/pap/pml/type"
)

type UnexpectedExpressionTypeException struct {
	*coreexception.PMException
}

func NewUnexpectedExpressionTypeException(objectType, castingType typepkg.Type) *UnexpectedExpressionTypeException {
	return &UnexpectedExpressionTypeException{
		PMException: coreexception.NewPMException(fmt.Sprintf(
			"expected expression type %s, got %s",
			pmltype.ToPMLString(castingType),
			pmltype.ToPMLString(objectType),
		)),
	}
}

package expression

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type Expression interface {
	pmlstatement.PMLStatementSerializable
	fmt.Stringer
	Type() typepkg.Type
	Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error)
	AsType(targetType typepkg.Type) (Expression, error)
}

func AsType(self Expression, targetType typepkg.Type) (Expression, error) {
	if !self.Type().IsCastableTo(targetType) && self.Type().Name() != targetType.Name() {
		return nil, pmlexception.NewUnexpectedExpressionTypeException(self.Type(), targetType)
	}
	return self, nil
}

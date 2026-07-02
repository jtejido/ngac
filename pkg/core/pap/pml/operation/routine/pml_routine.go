package routine

import (
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
)

type PMLRoutine struct {
	coreop.Routine
	pmlFormalParameters []param.FormalParameter
	signature           pmloperation.PMLOperationSignature
	ctx                 any
}

func NewPMLRoutine(name string, returnType typepkg.Type, formalParameters []param.FormalParameter) *PMLRoutine {
	return &PMLRoutine{
		Routine:             coreop.Routine{Operation: coreop.NewOperation(name, returnType, formalParameters, nil)},
		pmlFormalParameters: append([]param.FormalParameter{}, formalParameters...),
		signature:           pmloperation.NewPMLOperationSignature(pmloperation.OperationTypeRoutine, name, returnType, formalParameters, nil),
	}
}

func (o *PMLRoutine) GetSignature() pmloperation.PMLOperationSignature { return o.signature }
func (o *PMLRoutine) GetCtx() any                                      { return o.ctx }
func (o *PMLRoutine) SetCtx(ctx any)                                   { o.ctx = ctx }

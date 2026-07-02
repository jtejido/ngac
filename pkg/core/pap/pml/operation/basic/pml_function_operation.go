package basic

import (
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
)

var NodeNameParam = param.NewFormalParameter("node_name", typepkg.STRING_TYPE)

type PMLFunctionOperation struct {
	coreop.Function
	pmlFormalParameters []param.FormalParameter
	signature           pmloperation.PMLOperationSignature
	ctx                 any
}

func NewPMLFunctionOperation(name string, returnType typepkg.Type, formalParameters []param.FormalParameter) *PMLFunctionOperation {
	return &PMLFunctionOperation{
		Function:            coreop.Function{Operation: coreop.NewOperation(name, returnType, formalParameters, nil)},
		pmlFormalParameters: append([]param.FormalParameter{}, formalParameters...),
		signature:           pmloperation.NewPMLOperationSignature(pmloperation.OperationTypeFunction, name, returnType, formalParameters, nil),
	}
}

func (o *PMLFunctionOperation) GetSignature() pmloperation.PMLOperationSignature { return o.signature }
func (o *PMLFunctionOperation) GetCtx() any                                      { return o.ctx }
func (o *PMLFunctionOperation) SetCtx(ctx any)                                   { o.ctx = ctx }
func (o *PMLFunctionOperation) GetPMLFormalArgs() []param.FormalParameter {
	return append([]param.FormalParameter{}, o.pmlFormalParameters...)
}

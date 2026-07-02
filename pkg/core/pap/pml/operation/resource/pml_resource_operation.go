package resource

import (
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
)

type PMLResourceOperation struct {
	coreop.ResourceOperation
	pmlFormalParameters []param.FormalParameter
	signature           pmloperation.PMLOperationSignature
	ctx                 any
}

func NewPMLResourceOperation(name string, returnType typepkg.Type, formalParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) *PMLResourceOperation {
	return &PMLResourceOperation{
		ResourceOperation:   coreop.ResourceOperation{Operation: coreop.NewOperation(name, returnType, formalParameters, requiredCapabilities)},
		pmlFormalParameters: append([]param.FormalParameter{}, formalParameters...),
		signature:           pmloperation.NewPMLOperationSignature(pmloperation.OperationTypeResourceOp, name, returnType, formalParameters, requiredCapabilities),
	}
}

func NewPMLResourceOperationWithEvents(name string, returnType typepkg.Type, formalParameters, eventParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) *PMLResourceOperation {
	return &PMLResourceOperation{
		ResourceOperation:   coreop.ResourceOperation{Operation: coreop.NewOperationWithEvents(name, returnType, formalParameters, eventParameters, requiredCapabilities)},
		pmlFormalParameters: append([]param.FormalParameter{}, formalParameters...),
		signature:           pmloperation.NewPMLOperationSignatureWithEvents(pmloperation.OperationTypeResourceOp, name, returnType, formalParameters, eventParameters, requiredCapabilities),
	}
}

func (o *PMLResourceOperation) GetSignature() pmloperation.PMLOperationSignature { return o.signature }
func (o *PMLResourceOperation) GetCtx() any                                      { return o.ctx }
func (o *PMLResourceOperation) SetCtx(ctx any)                                   { o.ctx = ctx }

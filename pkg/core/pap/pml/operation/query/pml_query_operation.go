package query

import (
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
)

type PMLQueryOperation struct {
	coreop.QueryOperation
	pmlFormalParameters []param.FormalParameter
	signature           pmloperation.PMLOperationSignature
	ctx                 any
}

func NewPMLQueryOperation(name string, returnType typepkg.Type, formalParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) *PMLQueryOperation {
	return &PMLQueryOperation{
		QueryOperation:      coreop.QueryOperation{Operation: coreop.NewOperation(name, returnType, formalParameters, requiredCapabilities)},
		pmlFormalParameters: append([]param.FormalParameter{}, formalParameters...),
		signature:           pmloperation.NewPMLOperationSignature(pmloperation.OperationTypeQuery, name, returnType, formalParameters, requiredCapabilities),
	}
}

func NewPMLQueryOperationWithEvents(name string, returnType typepkg.Type, formalParameters, eventParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) *PMLQueryOperation {
	return &PMLQueryOperation{
		QueryOperation:      coreop.QueryOperation{Operation: coreop.NewOperationWithEvents(name, returnType, formalParameters, eventParameters, requiredCapabilities)},
		pmlFormalParameters: append([]param.FormalParameter{}, formalParameters...),
		signature:           pmloperation.NewPMLOperationSignatureWithEvents(pmloperation.OperationTypeQuery, name, returnType, formalParameters, eventParameters, requiredCapabilities),
	}
}

func (o *PMLQueryOperation) GetSignature() pmloperation.PMLOperationSignature { return o.signature }
func (o *PMLQueryOperation) GetCtx() any                                      { return o.ctx }
func (o *PMLQueryOperation) SetCtx(ctx any)                                   { o.ctx = ctx }

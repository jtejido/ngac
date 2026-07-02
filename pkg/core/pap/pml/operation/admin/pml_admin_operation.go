package admin

import (
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
)

type PMLAdminOperation struct {
	coreop.AdminOperation
	pmlFormalParameters []param.FormalParameter
	signature           pmloperation.PMLOperationSignature
	ctx                 any
}

func NewPMLAdminOperation(name string, returnType typepkg.Type, formalParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) *PMLAdminOperation {
	return &PMLAdminOperation{
		AdminOperation:      coreop.AdminOperation{Operation: coreop.NewOperation(name, returnType, formalParameters, requiredCapabilities)},
		pmlFormalParameters: append([]param.FormalParameter{}, formalParameters...),
		signature:           pmloperation.NewPMLOperationSignature(pmloperation.OperationTypeAdminOp, name, returnType, formalParameters, requiredCapabilities),
	}
}

func NewPMLAdminOperationWithEvents(name string, returnType typepkg.Type, formalParameters, eventParameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) *PMLAdminOperation {
	return &PMLAdminOperation{
		AdminOperation:      coreop.AdminOperation{Operation: coreop.NewOperationWithEvents(name, returnType, formalParameters, eventParameters, requiredCapabilities)},
		pmlFormalParameters: append([]param.FormalParameter{}, formalParameters...),
		signature:           pmloperation.NewPMLOperationSignatureWithEvents(pmloperation.OperationTypeAdminOp, name, returnType, formalParameters, eventParameters, requiredCapabilities),
	}
}

func (o *PMLAdminOperation) GetSignature() pmloperation.PMLOperationSignature { return o.signature }
func (o *PMLAdminOperation) GetCtx() any                                      { return o.ctx }
func (o *PMLAdminOperation) SetCtx(ctx any)                                   { o.ctx = ctx }

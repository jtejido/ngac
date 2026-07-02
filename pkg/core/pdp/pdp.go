package pdp

import (
	coreevent "github.com/jtejido/ngac/pkg/core/common/event"
	"github.com/jtejido/ngac/pkg/core/common/exception"
	coretx "github.com/jtejido/ngac/pkg/core/common/tx"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp/adjudication"
	"github.com/jtejido/ngac/pkg/core/pdp/bootstrap"
)

type PDP struct {
	pap              PolicyMachine
	eventSubscribers []coreevent.EventSubscriber
}

func NewPDP(pap PolicyMachine) *PDP {
	return &PDP{pap: pap, eventSubscribers: []coreevent.EventSubscriber{}}
}

func (p *PDP) RunTx(userCtx policyctx.UserContext, runner func(*PDPTx) (any, error)) (any, error) {
	return coretx.RunTx(p.pap, func() (any, error) {
		return runner(NewPDPTx(userCtx, p.pap, p.eventSubscribers...))
	})
}

func (p *PDP) Bootstrap(bootstrapper bootstrap.PolicyBootstrapper) error {
	exists, err := policyExists(p.pap)
	if err != nil {
		return err
	}
	if exists {
		return exception.NewBootstrapExistingPolicyException()
	}
	return bootstrapper.Bootstrap(p.pap)
}

func (p *PDP) AdjudicateOperation(user policyctx.UserContext, operationName string, rawArgs map[string]any) (any, error) {
	opAny, err := p.pap.Query().Operations().GetOperation(operationName)
	if err != nil {
		return nil, err
	}
	op, ok := opAny.(operation.Op)
	if !ok {
		return nil, exception.NewPMException("stored operation does not implement operation.Op")
	}
	args, err := op.ValidateArgs(rawArgs)
	if err != nil {
		return nil, err
	}
	return p.RunTx(user, func(tx *PDPTx) (any, error) {
		if pmlOp, ok := op.(pmloperation.PMLOperation); ok {
			execCtx, err := tx.BuildExecutionContext(user)
			if err != nil {
				return nil, err
			}
			pmlOp.SetCtx(execCtx)
		}
		return tx.ExecuteOperation(op, user, args)
	})
}

func (p *PDP) ExecutePML(user policyctx.UserContext, input string) (any, error) {
	return p.RunTx(user, func(tx *PDPTx) (any, error) {
		return tx.ExecutePML(input)
	})
}

func (p *PDP) AdjudicateRoutine(user policyctx.UserContext, operationRequests []adjudication.OperationRequest) error {
	_, err := p.RunTx(user, func(tx *PDPTx) (any, error) {
		for _, request := range operationRequests {
			opAny, err := p.pap.Query().Operations().GetOperation(request.Op)
			if err != nil {
				return nil, err
			}
			op, ok := opAny.(operation.Op)
			if !ok {
				return nil, exception.NewPMException("stored operation does not implement operation.Op")
			}
			args, err := op.ValidateArgs(request.Args)
			if err != nil {
				return nil, err
			}
			if pmlOp, ok := op.(pmloperation.PMLOperation); ok {
				execCtx, err := tx.BuildExecutionContext(user)
				if err != nil {
					return nil, err
				}
				pmlOp.SetCtx(execCtx)
			}
			if _, err := tx.ExecuteOperation(op, user, args); err != nil {
				return nil, err
			}
		}
		return nil, nil
	})
	return err
}

func (p *PDP) AddEventSubscriber(processor coreevent.EventSubscriber) {
	p.eventSubscribers = append(p.eventSubscribers, processor)
}

func (p *PDP) RemoveEventSubscriber(processor coreevent.EventSubscriber) {
	for i, subscriber := range p.eventSubscribers {
		if subscriber != processor {
			continue
		}
		p.eventSubscribers = append(p.eventSubscribers[:i], p.eventSubscribers[i+1:]...)
		return
	}
}

func (p *PDP) PublishEvent(eventCtx coreevent.EventContext) error {
	for _, subscriber := range p.eventSubscribers {
		subscriber.ProcessEvent(eventCtx)
	}
	return nil
}

var _ adjudication.AccessAdjudication = (*PDP)(nil)

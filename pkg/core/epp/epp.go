package epp

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/common/event"
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	opevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event/operation"
	subjectevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event/subject"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlroutine "github.com/jtejido/ngac/pkg/core/pap/pml/operation/routine"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp"
)

type EPP struct {
	pap pap.Runtime
	pdp *pdp.PDP
}

func NewEPP(pdpInstance *pdp.PDP, papInstance pap.Runtime) *EPP {
	return &EPP{pap: papInstance, pdp: pdpInstance}
}

func (e *EPP) SubscribeTo(publisher event.EventPublisher) {
	publisher.AddEventSubscriber(e)
}

func (e *EPP) ProcessEvent(eventCtx EventContext) {
	obligations, err := e.pap.Query().Obligations().GetObligations()
	if err != nil {
		return
	}

	snapshot := append([]obligation.Obligation{}, obligations...)
	for _, ob := range snapshot {
		authorCtx := ob.Author()
		_, err := e.pdp.RunTx(authorCtx, func(pdpTx *pdp.PDPTx) (any, error) {
			executionContext, err := pdpTx.BuildExecutionContext(authorCtx)
			if err != nil {
				return nil, err
			}
			executionContext.Scope().AddVariable("ctx", eventCtx.ToMap())

			copyCtx, err := executionContext.Copy()
			if err != nil {
				return nil, err
			}
			matched, err := e.matches(authorCtx, pdpTx, eventCtx, copyCtx, ob.EventPattern())
			if err != nil || !matched {
				return nil, err
			}

			responseCtx, err := executionContext.Copy()
			if err != nil {
				return nil, err
			}
			return nil, pdpTx.ExecuteObligationResponse(eventCtx, responseCtx, ob.Response())
		})
		if err != nil {
			continue
		}
	}
}

func (e *EPP) matches(userCtx policyctx.UserContext, pdpTx *pdp.PDPTx, eventCtx EventContext, executionContext *pmlcontext.ExecutionContext, eventPattern obevent.EventPattern) (bool, error) {
	subjectPattern, ok := eventPattern.SubjectPattern.(subjectevent.SubjectPattern)
	if !ok {
		return false, fmt.Errorf("invalid subject pattern %T", eventPattern.SubjectPattern)
	}
	subjectMatches, err := e.subjectMatches(pdpTx, executionContext, eventCtx.User(), subjectPattern)
	if err != nil || !subjectMatches {
		return subjectMatches, err
	}
	return e.operationMatches(userCtx, pdpTx, executionContext, eventCtx.OpName(), eventCtx.Args(), eventPattern.OperationPattern)
}

func (e *EPP) subjectMatches(pdpTx *pdp.PDPTx, executionContext *pmlcontext.ExecutionContext, eventContextUser obevent.EventContextUser, subjectPattern subjectevent.SubjectPattern) (bool, error) {
	routine := pmlroutine.NewPMLRoutine("subject_matches", typepkg.BOOLEAN_TYPE, []param.FormalParameter{})
	routine.Operation.WithExecutor(func(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (any, error) {
		runtime, ok := p.(pap.Runtime)
		if !ok {
			return nil, fmt.Errorf("invalid runtime %T", p)
		}
		return subjectPattern.Matches(eventContextUser, executionContext, runtime)
	})
	routine.SetCtx(executionContext)
	out, err := pdpTx.ExecuteOperation(routine, executionContext.Author(), arg.NewArgs())
	if err != nil {
		return false, err
	}
	return out.(bool), nil
}

func (e *EPP) operationMatches(userCtx policyctx.UserContext, pdpTx *pdp.PDPTx, executionContext *pmlcontext.ExecutionContext, opName string, rawArgs map[string]any, pattern any) (bool, error) {
	if _, ok := pattern.(opevent.AnyOperationPattern); ok {
		return true, nil
	}
	matchesPattern, ok := pattern.(opevent.MatchesOperationPattern)
	if !ok {
		return false, fmt.Errorf("invalid operation pattern %T", pattern)
	}
	if opName != matchesPattern.OpName() {
		return false, nil
	}
	return e.argsMatch(userCtx, pdpTx, executionContext, opName, rawArgs, matchesPattern.OnPattern())
}

func (e *EPP) argsMatch(userCtx policyctx.UserContext, pdpTx *pdp.PDPTx, executionContext *pmlcontext.ExecutionContext, opName string, rawArgs map[string]any, onPattern opevent.OnPattern) (bool, error) {
	matchFuncAny := onPattern.Function()
	matchFunc, ok := matchFuncAny.(operation.Op)
	if !ok {
		if len(onPattern.PatternArgs()) == 0 {
			return true, nil
		}
		return false, fmt.Errorf("invalid on-pattern function %T", matchFuncAny)
	}
	matchFuncOp, err := e.pap.Query().Operations().GetOperation(opName)
	if err != nil {
		return false, err
	}
	matchOperation, ok := matchFuncOp.(operation.Op)
	if !ok {
		return false, fmt.Errorf("stored operation does not implement operation.Op")
	}
	argsValue, err := matchOperation.ValidateEventContextArgs(rawArgs)
	if err != nil {
		return false, err
	}
	if err := e.checkAccessOnEventContextArgs(userCtx, argsValue); err != nil {
		return false, err
	}
	if pmlOp, ok := matchFunc.(interface{ SetCtx(any) }); ok {
		pmlOp.SetCtx(executionContext)
	}
	out, err := pdpTx.ExecuteOperation(matchFunc, executionContext.Author(), argsValue)
	if err != nil {
		return false, err
	}
	return out.(bool), nil
}

func (e *EPP) checkAccessOnEventContextArgs(userCtx policyctx.UserContext, argsValue arg.Args) error {
	for formalParameter, value := range argsValue.Map() {
		if !formalParameter.IsNode() {
			_ = value
			continue
		}
		req := reqcap.NewRequiredPrivilegeOnParameter(formalParameter, accessright.New())
		ok, err := req.IsSatisfied(e.pap, userCtx, arg.NewArgsFromMap(map[param.FormalParameter]any{formalParameter: value}))
		if err != nil {
			return err
		}
		if !ok {
			return pdp.UnauthorizedForTarget(e.pap.Query().Graph(), userCtx, policyctx.TargetNodeByID(0), accessright.New(), []string{})
		}
	}
	return nil
}

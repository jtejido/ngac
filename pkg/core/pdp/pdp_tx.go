package pdp

import (
	coreevent "github.com/jtejido/ngac/pkg/core/common/event"
	"github.com/jtejido/ngac/pkg/core/common/exception"
	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papmod "github.com/jtejido/ngac/pkg/core/pap/modification"
	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obresponse "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pap/serialization"
	pdpmod "github.com/jtejido/ngac/pkg/core/pdp/modification"
	pdpquery "github.com/jtejido/ngac/pkg/core/pdp/query"
)

type PDPTx struct {
	userCtx        policyctx.UserContext
	pap            PolicyMachine
	query          query.PolicyQuery
	modify         papmod.PolicyModification
	eventPublisher *PDPEventPublisher
}

func NewPDPTx(userCtx policyctx.UserContext, pap PolicyMachine, subscribers ...coreevent.EventSubscriber) *PDPTx {
	tx := &PDPTx{
		userCtx:        userCtx,
		pap:            pap,
		eventPublisher: NewPDPEventPublisher(subscribers),
	}
	tx.query = pdpquery.NewPolicyQueryAdjudicator(pap, userCtx)
	tx.modify = pdpmod.NewPolicyModificationAdjudicator(tx.executeAdminOperation, pap.Query().Graph(), pap.Query().Prohibitions())
	return tx
}

func (p *PDPTx) Query() query.PolicyQuery {
	return p.query
}

func (p *PDPTx) Modify() papmod.PolicyModification {
	return p.modify
}

func (p *PDPTx) Reset() error {
	if err := p.requireAdminOnBase(accessright.AdminPolicyReset.String(), "reset"); err != nil {
		return err
	}
	return p.pap.Reset()
}

func (p *PDPTx) Serialize(serializer serialization.PolicySerializer) (string, error) {
	if err := p.requireAdminOnBase(accessright.AdminPolicySerialize.String(), "serialize"); err != nil {
		return "", err
	}
	return p.pap.Serialize(serializer)
}

func (p *PDPTx) Deserialize(input string, deserializer serialization.PolicyDeserializer) error {
	if err := p.requireAdminOnBase(accessright.AdminPolicyDeserialize.String(), "deserialize"); err != nil {
		return err
	}
	return p.pap.Deserialize(input, deserializer)
}

func (p *PDPTx) BuildExecutionContext(userCtx policyctx.UserContext) (*pmlcontext.ExecutionContext, error) {
	execCtx, err := pmlcontext.NewExecutionContext(userCtx, runtimePAP(p.pap))
	if err != nil {
		return nil, err
	}
	execCtx.SetStatementRuntime(p)
	execCtx.SetOperationRuntime(runtimePAP(p.pap))
	return execCtx, nil
}

func (p *PDPTx) ExecutePML(input string) (any, error) {
	compiled, err := pml.NewPMLCompiler().CompilePML(runtimePAP(p.pap), input)
	if err != nil {
		return nil, err
	}
	execCtx, err := p.BuildExecutionContext(p.userCtx)
	if err != nil {
		return nil, err
	}
	stmtResult, err := execCtx.ExecuteStatements(compiled, arg.NewArgs())
	if err != nil {
		return nil, err
	}
	if ret, ok := stmtResult.(result.ReturnResult); ok {
		return ret.Value(), nil
	}
	return nil, nil
}

func (p *PDPTx) ExecuteObligationResponse(eventCtx coreevent.EventContext, execCtx *pmlcontext.ExecutionContext, response obresponse.ObligationResponse) error {
	if err := p.canExecuteObligationResponse(eventCtx); err != nil {
		return err
	}
	eventParam := param.NewFormalParameter(response.EventContextVariable, typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE))
	argsValue := arg.NewArgs()
	if _, err := argsValue.Put(eventParam, eventCtx.ToMap()); err != nil {
		return err
	}
	_, err := execCtx.ExecuteStatements(obligationResponseStatements(response), argsValue)
	return err
}

func (p *PDPTx) ExecuteOperation(op operation.Op, userCtx policyctx.UserContext, args arg.Args) (any, error) {
	if pmlOp, ok := op.(pmloperation.PMLOperation); ok && pmlOp.GetCtx() == nil {
		execCtx, err := p.BuildExecutionContext(userCtx)
		if err != nil {
			return nil, err
		}
		pmlOp.SetCtx(execCtx)
	}

	switch concrete := op.(type) {
	case operation.Routine:
		return concrete.Execute(p, userCtx, args)
	case *operation.Routine:
		return concrete.Execute(p, userCtx, args)
	default:
		if err := op.CanExecute(p.pap, userCtx, args); err != nil {
			return nil, err
		}
		resultValue, err := op.Execute(p.pap, userCtx, args)
		if err != nil {
			return nil, err
		}
		if isAdminOperation(op) {
			eventCtx, err := coreevent.EventContextFromUserContext(runtimePAP(p.pap), userCtx, op.GetName(), args.ToMap())
			if err != nil {
				return nil, err
			}
			if err := p.eventPublisher.PublishEvent(eventCtx); err != nil {
				return nil, err
			}
		}
		return resultValue, nil
	}
}

func (p *PDPTx) executeAdminOperation(op operation.Op, rawArgs map[string]any) (any, error) {
	argsValue, err := op.ValidateArgs(rawArgs)
	if err != nil {
		return nil, err
	}
	return p.ExecuteOperation(op, p.userCtx, argsValue)
}

func (p *PDPTx) canExecuteObligationResponse(eventCtx coreevent.EventContext) error {
	opAny, err := p.pap.Query().Operations().GetOperation(eventCtx.OpName())
	if err != nil {
		return err
	}
	op, ok := opAny.(operation.Op)
	if !ok {
		return exception.NewPMException("stored operation does not implement operation.Op")
	}
	argsValue, err := op.ValidateEventContextArgs(eventCtx.Args())
	if err != nil {
		return err
	}
	if err := p.checkRequiredPrivilegesOnEventUser(eventCtx.User(), argsValue); err != nil {
		return err
	}
	return p.checkRequiredPrivilegesOnEventArgs(op.GetFormalParameters(), argsValue)
}

func (p *PDPTx) checkRequiredPrivilegesOnEventUser(user obevent.EventContextUser, argsValue arg.Args) error {
	if user.IsUser() {
		req := reqcap.NewRequiredPrivilegeOnNode(user.Name, accessright.New())
		ok, err := req.IsSatisfied(p.pap, p.userCtx, argsValue)
		if err != nil {
			return err
		}
		if !ok {
			return UnauthorizedWithMessage("cannot respond to event: author has no privileges on user " + user.Name)
		}
		return nil
	}

	for _, attr := range user.Attrs {
		req := reqcap.NewRequiredPrivilegeOnNode(attr, accessright.New())
		ok, err := req.IsSatisfied(p.pap, p.userCtx, argsValue)
		if err != nil {
			return err
		}
		if !ok {
			return UnauthorizedWithMessage("cannot respond to event: author has no privileges on user attribute " + attr)
		}
	}
	return nil
}

func (p *PDPTx) checkRequiredPrivilegesOnEventArgs(formalParams []param.FormalParameter, argsValue arg.Args) error {
	for _, formalParam := range formalParams {
		if !formalParam.IsNode() {
			continue
		}
		req := reqcap.NewRequiredPrivilegeOnParameter(formalParam, accessright.New())
		ok, err := req.IsSatisfied(p.pap, p.userCtx, argsValue)
		if err != nil {
			return err
		}
		if !ok {
			return UnauthorizedWithMessage("cannot respond to event: author has no privileges on arg " + formalParam.Name())
		}
	}
	return nil
}

func (p *PDPTx) requireAdminOnBase(requiredAccessRight, action string) error {
	privileges, err := p.pap.Query().Access().ComputePrivileges(p.userCtx, policyctx.TargetNodeByID(admin.PMAdminBaseOA.NodeID()))
	if err != nil {
		return err
	}
	if !privileges.Contains(requiredAccessRight) {
		return UnauthorizedForOperation(p.pap.Query().Graph(), p.userCtx, action)
	}
	return nil
}

func policyExists(pap PolicyMachine) (bool, error) {
	nodes, err := pap.Query().Graph().Search(commonnode.ANY, map[string]string{})
	if err != nil {
		return false, err
	}
	for _, node := range nodes {
		if !admin.IsAdminPolicyNode(node.GetID()) {
			return true, nil
		}
	}

	prohibitions, err := pap.Query().Prohibitions().GetProhibitions()
	if err != nil {
		return false, err
	}
	if len(prohibitions) > 0 {
		return true, nil
	}

	obligations, err := pap.Query().Obligations().GetObligations()
	if err != nil {
		return false, err
	}
	if len(obligations) > 0 {
		return true, nil
	}

	resourceAccessRights, err := pap.PolicyStore().Operations().GetResourceAccessRights()
	if err != nil {
		return false, err
	}
	if len(resourceAccessRights) > 0 {
		return true, nil
	}

	operationNames, err := pap.PolicyStore().Operations().GetOperationNames()
	if err != nil {
		return false, err
	}
	return len(operationNames) > 0, nil
}

func runtimePAP(machine PolicyMachine) *pap.PAP {
	papInstance, ok := machine.(interface{ CorePAP() *pap.PAP })
	if ok {
		return papInstance.CorePAP()
	}
	if direct, ok := machine.(*pap.PAP); ok {
		return direct
	}
	panic("policy machine does not expose *pap.PAP runtime")
}

func isAdminOperation(op operation.Op) bool {
	marker, ok := any(op).(interface{ IsAdminOperation() bool })
	return ok && marker.IsAdminOperation()
}

var _ papmod.PolicyMachine = (*PDPTx)(nil)
var _ pap.Runtime = (*PDPTx)(nil)

func obligationResponseStatements(response obresponse.ObligationResponse) []statement.PMLStatement {
	out := make([]statement.PMLStatement, 0, len(response.Statements))
	for _, value := range response.Statements {
		stmtValue, ok := value.(statement.PMLStatement)
		if !ok {
			continue
		}
		out = append(out, stmtValue)
	}
	return out
}

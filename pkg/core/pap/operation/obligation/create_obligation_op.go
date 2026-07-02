package obligation

import (
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var (
	AuthorParam             = param.NewNodeIDFormalParameter("author").FormalParameter
	EventPatternParam       = param.NewFormalParameter("event_pattern", typepkg.EventPatternType{})
	ObligationResponseParam = param.NewFormalParameter("obligation_response", typepkg.ObligationResponseType{})
)

func init() {
	operation.RegisterAdminOperation(NewCreateObligationOp())
}

func NewCreateObligationOp() operation.AdminOperation {
	op := operation.NewAdminOperationOnNode("create_obligation", typepkg.VOID_TYPE, []param.FormalParameter{AuthorParam, operation.NameParam, EventPatternParam, ObligationResponseParam}, admin.PMAdminObligations, accessright.AdminObligationCreate)
	op.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		authorVal, err := args.Get(AuthorParam)
		if err != nil {
			return nil, err
		}
		nameVal, err := args.Get(operation.NameParam)
		if err != nil {
			return nil, err
		}
		eventVal, err := args.Get(EventPatternParam)
		if err != nil {
			return nil, err
		}
		respVal, err := args.Get(ObligationResponseParam)
		if err != nil {
			return nil, err
		}
		eventPattern, _ := eventVal.(event.EventPattern)
		obligationResponse, _ := respVal.(response.ObligationResponse)
		return nil, p.Modify().Obligations().CreateObligation(policyctx.UserNodeByID(authorVal.(int64)), nameVal.(string), eventPattern, obligationResponse)
	})
	return op
}

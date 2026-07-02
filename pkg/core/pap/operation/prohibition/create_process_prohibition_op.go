package prohibition

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

var (
	UserIDParam  = param.NewNodeIDFormalParameter("user_id").FormalParameter
	ProcessParam = param.NewFormalParameter("process", typepkg.STRING_TYPE)
)

func init() {
	operation.RegisterAdminOperation(NewCreateProcessProhibitionOp())
}

func NewCreateProcessProhibitionOp() ProhibitionOp {
	req := reqcap.NewRequiredCapability(
		reqcap.NewRequiredPrivilegeOnParameter(UserIDParam, accessright.NewAdmin(accessright.AdminProhibitionProcessCreate)),
		reqcap.NewRequiredPrivilegeOnParameter(InclusionSetParam, accessright.NewAdmin(accessright.AdminProhibitionInclusionCreate)),
		reqcap.NewRequiredPrivilegeOnParameter(ExclusionSetParam, accessright.NewAdmin(accessright.AdminProhibitionExclusionCreate)),
	)
	op := newProhibitionOp("create_process_prohibition", []param.FormalParameter{operation.NameParam, UserIDParam, ProcessParam, operation.ARSetParam, InclusionSetParam, ExclusionSetParam, IsConjunctiveParam}, req)
	op.AdminOperation.Operation.WithExecutor(func(p modification.PolicyMachine, _ policyctx.UserContext, args arg.Args) (any, error) {
		nameVal, err := args.Get(operation.NameParam)
		if err != nil {
			return nil, err
		}
		userVal, err := args.Get(UserIDParam)
		if err != nil {
			return nil, err
		}
		processVal, err := args.Get(ProcessParam)
		if err != nil {
			return nil, err
		}
		arsetVal, err := args.Get(operation.ARSetParam)
		if err != nil {
			return nil, err
		}
		incVal, err := args.Get(InclusionSetParam)
		if err != nil {
			return nil, err
		}
		excVal, err := args.Get(ExclusionSetParam)
		if err != nil {
			return nil, err
		}
		conjVal, err := args.Get(IsConjunctiveParam)
		if err != nil {
			return nil, err
		}
		return nil, p.Modify().Prohibitions().CreateProcessProhibition(nameVal.(string), userVal.(int64), processVal.(string), accessright.New(toStringSlice(arsetVal)...), toIDSet(incVal), toIDSet(excVal), conjVal.(bool))
	})
	return op
}

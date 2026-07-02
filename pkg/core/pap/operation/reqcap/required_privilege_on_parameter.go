package reqcap

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type RequiredPrivilegeOnParameter struct {
	param    param.FormalParameter
	required accessright.AccessRightSet
}

func NewRequiredPrivilegeOnParameter(formalParam param.FormalParameter, required accessright.AccessRightSet) RequiredPrivilegeOnParameter {
	return RequiredPrivilegeOnParameter{param: formalParam, required: required}
}

func (r RequiredPrivilegeOnParameter) GetRequired() accessright.AccessRightSet { return r.required }
func (r RequiredPrivilegeOnParameter) Param() param.FormalParameter            { return r.param }

func (r RequiredPrivilegeOnParameter) IsSatisfied(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (bool, error) {
	if p == nil || p.Query() == nil || p.Query().Access() == nil || p.Query().Graph() == nil {
		return false, nil
	}
	nodeIDs, err := resolveNodeIDs(p, args, r.param)
	if err != nil {
		return false, err
	}
	for _, id := range nodeIDs {
		privs, err := p.Query().Access().ComputePrivileges(userCtx, policyctx.TargetNodeByID(id))
		if err != nil {
			return false, err
		}
		if !containsAll(privs, r.required) || privs.IsEmpty() {
			return false, nil
		}
	}
	return true, nil
}

func resolveNodeIDs(p modification.PolicyMachine, args arg.Args, formalParam param.FormalParameter) ([]int64, error) {
	value, err := args.Get(formalParam)
	if err != nil {
		return nil, err
	}
	switch v := value.(type) {
	case int64:
		return []int64{v}, nil
	case []any:
		out := make([]int64, 0, len(v))
		for _, x := range v {
			if id, ok := x.(int64); ok {
				out = append(out, id)
				continue
			}
			if name, ok := x.(string); ok {
				id, err := p.Query().Graph().GetNodeID(name)
				if err != nil {
					return nil, err
				}
				out = append(out, id)
			}
		}
		return out, nil
	case []int64:
		return append([]int64{}, v...), nil
	case []string:
		out := make([]int64, 0, len(v))
		for _, name := range v {
			id, err := p.Query().Graph().GetNodeID(name)
			if err != nil {
				return nil, err
			}
			out = append(out, id)
		}
		return out, nil
	case string:
		id, err := p.Query().Graph().GetNodeID(v)
		if err != nil {
			return nil, err
		}
		return []int64{id}, nil
	default:
		return nil, nil
	}
}

func containsAll(have, required accessright.AccessRightSet) bool {
	for ar := range required {
		if !have.Contains(ar) {
			return false
		}
	}
	return true
}

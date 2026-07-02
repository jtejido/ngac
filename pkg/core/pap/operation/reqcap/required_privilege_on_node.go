package reqcap

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type RequiredPrivilegeOnNode struct {
	name     string
	required accessright.AccessRightSet
}

func NewRequiredPrivilegeOnNode(name string, required accessright.AccessRightSet) RequiredPrivilegeOnNode {
	return RequiredPrivilegeOnNode{name: name, required: required}
}

func (r RequiredPrivilegeOnNode) GetRequired() accessright.AccessRightSet { return r.required }
func (r RequiredPrivilegeOnNode) GetName() string                         { return r.name }

func (r RequiredPrivilegeOnNode) IsSatisfied(p modification.PolicyMachine, userCtx policyctx.UserContext, _ arg.Args) (bool, error) {
	if p == nil || p.Query() == nil || p.Query().Access() == nil || p.Query().Graph() == nil {
		return false, nil
	}
	nodeID, err := p.Query().Graph().GetNodeID(r.name)
	if err != nil {
		return false, err
	}
	arset, err := p.Query().Access().ComputePrivileges(userCtx, policyctx.TargetNodeByID(nodeID))
	if err != nil {
		return false, err
	}
	return containsAll(arset, r.required), nil
}

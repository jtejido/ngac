package operation

import (
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
)

type AdminOperation struct{ Operation }

func (AdminOperation) IsAdminOperation() bool { return true }

func NewAdminOperation(name string, returnType typepkg.Type, parameters []param.FormalParameter, requiredCapabilities []reqcap.RequiredCapability) AdminOperation {
	return AdminOperation{Operation: NewOperation(name, returnType, parameters, requiredCapabilities)}
}

func NewAdminOperationOnNode(name string, returnType typepkg.Type, parameters []param.FormalParameter, target admin.AdminPolicyNode, ar accessright.AdminAccessRight) AdminOperation {
	rc := reqcap.NewRequiredCapability(reqcap.NewRequiredPrivilegeOnNode(target.NodeName(), accessright.NewAdmin(ar)))
	return AdminOperation{Operation: NewOperation(name, returnType, parameters, []reqcap.RequiredCapability{rc})}
}

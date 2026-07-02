package bootstrap

import (
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	pml "github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type PMLBootstrapperWithSuper struct {
	pml string
}

func NewPMLBootstrapperWithSuper(input string) PMLBootstrapperWithSuper {
	return PMLBootstrapperWithSuper{pml: input}
}

func (b PMLBootstrapperWithSuper) Bootstrap(pm modification.PolicyMachine) error {
	papInstance, err := runtimePAP(pm)
	if err != nil {
		return err
	}

	return papInstance.RunTx(func(tx *corepap.PAP) error {
		graph := tx.Modify().Graph()

		superUAID, err := graph.CreateUserAttribute("@super", []int64{admin.PMAdminPC.NodeID()})
		if err != nil {
			return err
		}
		pmAdminUsersID, err := graph.CreateUserAttribute("@pm_admin_users", []int64{admin.PMAdminPC.NodeID()})
		if err != nil {
			return err
		}
		superUserID, err := graph.CreateUser("super", []int64{superUAID, pmAdminUsersID})
		if err != nil {
			return err
		}

		if err := graph.Associate(superUAID, admin.PMAdminBaseOA.NodeID(), accessright.AdminWildcardAccessRightSet()); err != nil {
			return err
		}
		if err := graph.Associate(superUAID, pmAdminUsersID, accessright.AdminWildcardAccessRightSet()); err != nil {
			return err
		}

		obligationPML := `
create obligation "grant_super_on_new_ua_assigned_to_pc"
when any user
performs "create_user_attribute" on (descendants) {
    pcs := get_policy_class_ids()
    foreach pcId in pcs {
        if contains(arr=descendants, element=pcId) {
            return true
        }
    }

    return false
}
do(ctx) {
    associate "@super" to ctx.args.name with ["admin:*"]
}

create obligation "grant_super_on_new_oa_assigned_to_pc"
when any user
performs "create_object_attribute" on (descendants) {
    pcs := get_policy_class_ids()
    foreach pcId in pcs {
        if contains(arr=descendants, element=pcId) {
            return true
        }
    }

    return false
}
do(ctx) {
    associate "@super" to ctx.args.name with ["admin:*"]
}

create obligation "grant_super_on_attr_assigned_to_pc"
when any user
performs "assign" on (descendants) {
    pcs := get_policy_class_ids()
    foreach pcId in pcs {
        if contains(arr=descendants, element=pcId) {
            return true
        }
    }

    return false
}
do(ctx) {
    associate "@super" to name(id=ctx.args.ascendant) with ["admin:*"]
}
`
		if _, err := pml.Execute(tx, policyctx.UserNodeByID(superUserID), obligationPML); err != nil {
			return err
		}
		_, err = pml.Execute(tx, policyctx.UserNodeByID(superUserID), b.pml)
		return err
	})
}

var _ PolicyBootstrapper = PMLBootstrapperWithSuper{}

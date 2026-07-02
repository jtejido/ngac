package bootstrap

import (
	"fmt"

	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type PMLBootstrapper struct {
	bootstrapUser string
	pml           string
}

func NewPMLBootstrapper(bootstrapUser, input string) PMLBootstrapper {
	return PMLBootstrapper{
		bootstrapUser: bootstrapUser,
		pml:           input,
	}
}

func (b PMLBootstrapper) Bootstrap(pm modification.PolicyMachine) error {
	papInstance, err := runtimePAP(pm)
	if err != nil {
		return err
	}

	return papInstance.RunTx(func(tx *corepap.PAP) error {
		pc, err := tx.Modify().Graph().CreatePolicyClass("bootstrap")
		if err != nil {
			return err
		}
		ua, err := tx.Modify().Graph().CreateUserAttribute("bootstrapper", []int64{pc})
		if err != nil {
			return err
		}
		bootstrapUserID, err := tx.Modify().Graph().CreateUser(b.bootstrapUser, []int64{ua})
		if err != nil {
			return err
		}

		if _, err := pml.Execute(tx, policyctx.UserNodeByID(bootstrapUserID), b.pml); err != nil {
			return err
		}

		if err := tx.Modify().Graph().Deassign(bootstrapUserID, []int64{ua}); err != nil {
			return err
		}
		if err := tx.Modify().Graph().DeleteNode(ua); err != nil {
			return err
		}
		return tx.Modify().Graph().DeleteNode(pc)
	})
}

var _ PolicyBootstrapper = PMLBootstrapper{}

func runtimePAP(pm modification.PolicyMachine) (*corepap.PAP, error) {
	if papInstance, ok := pm.(*corepap.PAP); ok {
		return papInstance, nil
	}
	if carrier, ok := pm.(interface{ CorePAP() *corepap.PAP }); ok {
		return carrier.CorePAP(), nil
	}
	return nil, fmt.Errorf("bootstrap requires *pap.PAP-compatible value, got %T", pm)
}

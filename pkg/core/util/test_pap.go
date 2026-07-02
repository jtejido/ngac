package util

import (
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

type TestPAP struct {
	*coremempap.MemoryPAP
}

func NewTestPAP() (*TestPAP, error) {
	pap, err := coremempap.New()
	if err != nil {
		return nil, err
	}
	pap.WithIDGenerator(TestIDGenerator{})
	return &TestPAP{MemoryPAP: pap}, nil
}

func (p *TestPAP) Check(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext, rightsToCheck []string) error {
	computed, err := p.Query().Access().ComputePrivileges(userCtx, targetCtx)
	if err != nil {
		return err
	}
	return p.checkOrThrow(userCtx, targetCtx, computed, rightsToCheck)
}

func (p *TestPAP) CheckByTargetID(userCtx policyctx.UserContext, targetID int64, rightsToCheck []string) error {
	return p.Check(userCtx, policyctx.TargetNodeByID(targetID), rightsToCheck)
}

func (p *TestPAP) CheckAdminRight(userCtx policyctx.UserContext, targetID int64, accessRight accessright.AdminAccessRight) error {
	return p.Check(userCtx, policyctx.TargetNodeByID(targetID), []string{accessRight.String()})
}

func (p *TestPAP) checkOrThrow(userCtx policyctx.UserContext, targetCtx policyctx.TargetContext, computed accessright.AccessRightSet, required []string) error {
	if !computed.ContainsAll(required) || (len(required) == 0 && computed.IsEmpty()) {
		return pdpunauth.ForTarget(p.Query().Graph(), userCtx, targetCtx, computed, required)
	}
	return nil
}

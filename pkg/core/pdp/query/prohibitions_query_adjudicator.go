package query

import (
	"errors"

	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/pdp/adjudication"
	pdpunauth "github.com/jtejido/ngac/pkg/core/pdp/unauthorized"
)

type ProhibitionsQueryAdjudicator struct {
	adjudication.Adjudicator
}

func NewProhibitionsQueryAdjudicator(pap adjudication.PolicyQueryProvider, userCtx policyctx.UserContext) ProhibitionsQueryAdjudicator {
	return ProhibitionsQueryAdjudicator{Adjudicator: adjudication.NewAdjudicator(pap, userCtx)}
}

func (p ProhibitionsQueryAdjudicator) GetProhibitions() ([]prohibition.Prohibition, error) {
	prohibitions, err := p.PolicyQuery().Prohibitions().GetProhibitions()
	if err != nil {
		return nil, err
	}
	return p.filterProhibitions(prohibitions)
}

func (p ProhibitionsQueryAdjudicator) GetNodeProhibitions(nodeID int64) ([]prohibition.Prohibition, error) {
	prohibitions, err := p.PolicyQuery().Prohibitions().GetNodeProhibitions(nodeID)
	if err != nil {
		return nil, err
	}
	return p.filterProhibitions(prohibitions)
}

func (p ProhibitionsQueryAdjudicator) GetProcessProhibitions(process string) ([]prohibition.Prohibition, error) {
	prohibitions, err := p.PolicyQuery().Prohibitions().GetProcessProhibitions(process)
	if err != nil {
		return nil, err
	}
	return p.filterProhibitions(prohibitions)
}

func (p ProhibitionsQueryAdjudicator) GetProhibition(name string) (*prohibition.Prohibition, error) {
	prohibitionValue, err := p.PolicyQuery().Prohibitions().GetProhibition(name)
	if err != nil {
		return nil, err
	}
	if err := p.checkCanQueryProhibition(*prohibitionValue); err != nil {
		return nil, err
	}
	return prohibitionValue, nil
}

func (p ProhibitionsQueryAdjudicator) ProhibitionExists(name string) (bool, error) {
	exists, err := p.PolicyQuery().Prohibitions().ProhibitionExists(name)
	if err != nil || !exists {
		return exists, err
	}
	prohibitionValue, err := p.PolicyQuery().Prohibitions().GetProhibition(name)
	if err != nil {
		return false, err
	}
	if err := p.checkCanQueryProhibition(*prohibitionValue); err != nil {
		var unauthorized *pdpunauth.UnauthorizedException
		if errors.As(err, &unauthorized) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (p ProhibitionsQueryAdjudicator) GetInheritedProhibitionsFor(subjectID int64) ([]prohibition.Prohibition, error) {
	prohibitions, err := p.PolicyQuery().Prohibitions().GetInheritedProhibitionsFor(subjectID)
	if err != nil {
		return nil, err
	}
	return p.filterProhibitions(prohibitions)
}

func (p ProhibitionsQueryAdjudicator) GetProhibitionsWithContainer(containerID int64) ([]prohibition.Prohibition, error) {
	prohibitions, err := p.PolicyQuery().Prohibitions().GetProhibitionsWithContainer(containerID)
	if err != nil {
		return nil, err
	}
	return p.filterProhibitions(prohibitions)
}

func (p ProhibitionsQueryAdjudicator) filterProhibitions(prohibitions []prohibition.Prohibition) ([]prohibition.Prohibition, error) {
	filtered := make([]prohibition.Prohibition, 0, len(prohibitions))
	for _, pro := range prohibitions {
		if err := p.checkCanQueryProhibition(pro); err != nil {
			var unauthorized *pdpunauth.UnauthorizedException
			if errors.As(err, &unauthorized) {
				continue
			}
			return nil, err
		}
		filtered = append(filtered, pro)
	}
	return filtered, nil
}

func (p ProhibitionsQueryAdjudicator) checkCanQueryProhibition(pro prohibition.Prohibition) error {
	if nodeID, ok := pro.SubjectNodeID(); ok {
		if err := p.Check(p.UserContext(), policyctx.TargetNodeByID(nodeID), accessright.AdminProhibitionList); err != nil {
			return err
		}
	}
	if userID, ok := pro.SubjectUserID(); ok {
		if err := p.Check(p.UserContext(), policyctx.TargetNodeByID(userID), accessright.AdminProhibitionList); err != nil {
			return err
		}
	}
	for id := range pro.Inclusions() {
		if err := p.Check(p.UserContext(), policyctx.TargetNodeByID(id), accessright.AdminProhibitionList); err != nil {
			return err
		}
	}
	for id := range pro.Exclusions() {
		if err := p.Check(p.UserContext(), policyctx.TargetNodeByID(id), accessright.AdminProhibitionList); err != nil {
			return err
		}
	}
	return nil
}

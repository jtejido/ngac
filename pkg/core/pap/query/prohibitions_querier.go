package query

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	papdag "github.com/jtejido/ngac/pkg/core/pap/graph/dag"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

type ProhibitionsQuerier struct {
	Querier
}

func NewProhibitionsQuerier(policyStore store.PolicyStore) ProhibitionsQuerier {
	return ProhibitionsQuerier{Querier: NewQuerier(policyStore)}
}

func (q ProhibitionsQuerier) GetProhibitions() ([]prohibition.Prohibition, error) {
	return q.store.Prohibitions().GetAllProhibitions()
}

func (q ProhibitionsQuerier) GetNodeProhibitions(nodeID int64) ([]prohibition.Prohibition, error) {
	return q.store.Prohibitions().GetNodeProhibitions(nodeID)
}

func (q ProhibitionsQuerier) GetProcessProhibitions(process string) ([]prohibition.Prohibition, error) {
	return q.store.Prohibitions().GetProcessProhibitions(process)
}

func (q ProhibitionsQuerier) GetProhibition(name string) (*prohibition.Prohibition, error) {
	exists, err := q.store.Prohibitions().ProhibitionExists(name)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, exception.NewProhibitionDoesNotExistException(name)
	}
	return q.store.Prohibitions().GetProhibition(name)
}

func (q ProhibitionsQuerier) ProhibitionExists(name string) (bool, error) {
	return q.store.Prohibitions().ProhibitionExists(name)
}

func (q ProhibitionsQuerier) GetInheritedProhibitionsFor(subjectID int64) ([]prohibition.Prohibition, error) {
	pros := []prohibition.Prohibition{}
	walker := papdag.NewDepthFirstGraphWalker(q.store.Graph().GetAdjacentDescendants)
	walker.WithVisitor(func(n int64) error {
		nodePros, err := q.GetNodeProhibitions(n)
		if err != nil {
			return err
		}
		pros = append(pros, nodePros...)
		return nil
	})
	if err := walker.Walk(subjectID); err != nil {
		return nil, err
	}
	return pros, nil
}

func (q ProhibitionsQuerier) GetProhibitionsWithContainer(containerID int64) ([]prohibition.Prohibition, error) {
	prohibitions, err := q.GetProhibitions()
	if err != nil {
		return nil, err
	}
	out := []prohibition.Prohibition{}
	for _, p := range prohibitions {
		if _, ok := p.Inclusions()[containerID]; ok {
			out = append(out, p)
			continue
		}
		if _, ok := p.Exclusions()[containerID]; ok {
			out = append(out, p)
		}
	}
	return out, nil
}

package pap

import "github.com/jtejido/ngac/pkg/core/common/graph/node"

type PAPTestInitializer struct {
	PAP *PAP
}

func (p *PAPTestInitializer) SetPAP(pap *PAP) {
	p.PAP = pap
}

func (p PAPTestInitializer) Node(name string) (*node.Node, error) {
	return p.PAP.Query().Graph().GetNodeByName(name)
}

func (p PAPTestInitializer) ID(name string) (int64, error) {
	n, err := p.Node(name)
	if err != nil {
		return 0, err
	}
	return n.GetID(), nil
}

func (p PAPTestInitializer) IDs(names ...string) ([]int64, error) {
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		id, err := p.ID(name)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func (p PAPTestInitializer) ContainsID(ids []int64, name string) (bool, error) {
	id, err := p.ID(name)
	if err != nil {
		return false, err
	}
	for _, candidate := range ids {
		if candidate == id {
			return true, nil
		}
	}
	return false, nil
}

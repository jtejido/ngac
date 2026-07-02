package store

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type MemoryPolicy struct {
	graph                  map[int64]Vertex
	nameToIDs              map[string]int64
	resourceAccessRights   accessright.AccessRightSet
	pcs                    map[int64]struct{}
	nodeProhibitions       map[int64][]prohibition.Prohibition
	processProhibitions    map[string][]prohibition.Prohibition
	nodeProhibitionRefs    map[string]int64
	processProhibitionRefs map[string]processProhibitionRef
	obligations            []obligation.Obligation
	operations             map[string]any
}

type processProhibitionRef struct {
	userID  int64
	process string
}

func NewMemoryPolicy() *MemoryPolicy {
	p := &MemoryPolicy{}
	p.Reset()
	return p
}

func (p *MemoryPolicy) Reset() {
	p.graph = map[int64]Vertex{}
	p.nameToIDs = map[string]int64{}
	p.pcs = map[int64]struct{}{}
	p.resourceAccessRights = accessright.New()
	p.nodeProhibitions = map[int64][]prohibition.Prohibition{}
	p.processProhibitions = map[string][]prohibition.Prohibition{}
	p.nodeProhibitionRefs = map[string]int64{}
	p.processProhibitionRefs = map[string]processProhibitionRef{}
	p.obligations = []obligation.Obligation{}
	p.operations = map[string]any{}
}

func (p *MemoryPolicy) AddNode(vertex Vertex) {
	p.graph[vertex.ID()] = vertex
	p.nameToIDs[vertex.Name()] = vertex.ID()
	if vertex.Type() == node.PC {
		p.pcs[vertex.ID()] = struct{}{}
	}
}

func (p *MemoryPolicy) AddNodeProhibition(nodeID int64, prohibitionValue prohibition.Prohibition) {
	p.nodeProhibitions[nodeID] = append(p.nodeProhibitions[nodeID], prohibitionValue)
	p.nodeProhibitionRefs[prohibitionName(prohibitionValue)] = nodeID
}

func (p *MemoryPolicy) AddProcessProhibition(userID int64, process string, prohibitionValue prohibition.Prohibition) {
	p.processProhibitions[process] = append(p.processProhibitions[process], prohibitionValue)
	p.processProhibitionRefs[prohibitionName(prohibitionValue)] = processProhibitionRef{userID: userID, process: process}
}

func (p *MemoryPolicy) DeleteProhibition(prohibitionValue prohibition.Prohibition) {
	name := prohibitionName(prohibitionValue)
	if nodeID, ok := p.nodeProhibitionRefs[name]; ok {
		p.nodeProhibitions[nodeID] = removeProhibition(p.nodeProhibitions[nodeID], prohibitionValue)
		if len(p.nodeProhibitions[nodeID]) == 0 {
			delete(p.nodeProhibitions, nodeID)
		}
		delete(p.nodeProhibitionRefs, name)
		return
	}
	if ref, ok := p.processProhibitionRefs[name]; ok {
		p.processProhibitions[ref.process] = removeProhibition(p.processProhibitions[ref.process], prohibitionValue)
		if len(p.processProhibitions[ref.process]) == 0 {
			delete(p.processProhibitions, ref.process)
		}
		delete(p.processProhibitionRefs, name)
	}
}

func removeProhibition(list []prohibition.Prohibition, target prohibition.Prohibition) []prohibition.Prohibition {
	for i, item := range list {
		if prohibitionName(item) == prohibitionName(target) {
			return append(list[:i], list[i+1:]...)
		}
	}
	return list
}

func prohibitionName(p prohibition.Prohibition) string {
	switch v := any(p).(type) {
	case prohibition.NodeProhibition:
		return v.Name
	case *prohibition.NodeProhibition:
		return v.Name
	case prohibition.ProcessProhibition:
		return v.Name
	case *prohibition.ProcessProhibition:
		return v.Name
	case *prohibition.Prohibition:
		return v.Name
	case prohibition.Prohibition:
		return v.Name
	default:
		return ""
	}
}

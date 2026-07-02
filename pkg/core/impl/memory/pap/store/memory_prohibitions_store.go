package store

import "github.com/jtejido/ngac/pkg/core/common/exception"
import "github.com/jtejido/ngac/pkg/core/common/prohibition"
import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

type MemoryProhibitionsStore struct {
	MemoryStore
}

func NewMemoryProhibitionsStore(policy *MemoryPolicy, tx *MemoryTx, txCmdTracker *TxCmdTracker) *MemoryProhibitionsStore {
	return &MemoryProhibitionsStore{MemoryStore: NewMemoryStore(policy, tx, txCmdTracker)}
}

func (s *MemoryProhibitionsStore) CreateNodeProhibition(name string, nodeID int64, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	nodeProhibition := prohibition.NewNodeProhibition(name, nodeID, arset, inclusionSet, exclusionSet, isConjunctive)
	s.policy.AddNodeProhibition(nodeID, *nodeProhibition.Prohibition)
	s.txCmdTracker.TrackOp(*s.tx, CreateProhibitionTxCmd{prohibition: *nodeProhibition.Prohibition})
	return nil
}

func (s *MemoryProhibitionsStore) CreateProcessProhibition(name string, userID int64, process string, arset accessright.AccessRightSet, inclusionSet, exclusionSet map[int64]struct{}, isConjunctive bool) error {
	processProhibition := prohibition.NewProcessProhibition(name, userID, process, arset, inclusionSet, exclusionSet, isConjunctive)
	s.policy.AddProcessProhibition(userID, process, *processProhibition.Prohibition)
	s.txCmdTracker.TrackOp(*s.tx, CreateProhibitionTxCmd{prohibition: *processProhibition.Prohibition})
	return nil
}

func (s *MemoryProhibitionsStore) DeleteProhibition(name string) error {
	old, err := s.GetProhibition(name)
	if err != nil {
		return err
	}
	cmd := DeleteProhibitionTxCmd{prohibitionToDelete: *old}
	if nodeID, ok := s.policy.nodeProhibitionRefs[name]; ok {
		nodeIDCopy := nodeID
		cmd.nodeID = &nodeIDCopy
	} else if ref, ok := s.policy.processProhibitionRefs[name]; ok {
		userIDCopy := ref.userID
		cmd.userID = &userIDCopy
		cmd.process = ref.process
	}
	s.policy.DeleteProhibition(*old)
	s.txCmdTracker.TrackOp(*s.tx, cmd)
	return nil
}

func (s *MemoryProhibitionsStore) GetAllProhibitions() ([]prohibition.Prohibition, error) {
	all := []prohibition.Prohibition{}
	for _, pros := range s.policy.nodeProhibitions {
		all = append(all, pros...)
	}
	for _, pros := range s.policy.processProhibitions {
		all = append(all, pros...)
	}
	return all, nil
}

func (s *MemoryProhibitionsStore) GetNodeProhibitions(nodeID int64) ([]prohibition.Prohibition, error) {
	return append([]prohibition.Prohibition{}, s.policy.nodeProhibitions[nodeID]...), nil
}

func (s *MemoryProhibitionsStore) GetProcessProhibitions(process string) ([]prohibition.Prohibition, error) {
	return append([]prohibition.Prohibition{}, s.policy.processProhibitions[process]...), nil
}

func (s *MemoryProhibitionsStore) GetProhibition(name string) (*prohibition.Prohibition, error) {
	for _, subjectPros := range s.policy.nodeProhibitions {
		for _, p := range subjectPros {
			if prohibitionName(p) == name {
				cp := p
				return &cp, nil
			}
		}
	}
	for _, processPros := range s.policy.processProhibitions {
		for _, p := range processPros {
			if prohibitionName(p) == name {
				cp := p
				return &cp, nil
			}
		}
	}
	return nil, exception.NewProhibitionDoesNotExistException(name)
}

func (s *MemoryProhibitionsStore) ProhibitionExists(name string) (bool, error) {
	_, err := s.GetProhibition(name)
	if err != nil {
		if _, ok := err.(*exception.ProhibitionDoesNotExistException); ok {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

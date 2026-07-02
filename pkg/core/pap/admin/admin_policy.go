package admin

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/store"
)

func IsAdminPolicyAssignment(asc, desc int64) bool {
	isBaseToPC := asc == PMAdminBaseOA.NodeID() && desc == PMAdminPC.NodeID()
	isPCsToBase := asc == PMAdminPolicyClasses.NodeID() && desc == PMAdminBaseOA.NodeID()
	isOpsToBase := asc == PMAdminOperations.NodeID() && desc == PMAdminBaseOA.NodeID()
	isRoutinesToBase := asc == PMAdminRoutines.NodeID() && desc == PMAdminBaseOA.NodeID()
	isObligationsToBase := asc == PMAdminObligations.NodeID() && desc == PMAdminBaseOA.NodeID()
	isProhibitionsToBase := asc == PMAdminProhibitions.NodeID() && desc == PMAdminBaseOA.NodeID()
	return isBaseToPC || isPCsToBase || isOpsToBase || isRoutinesToBase || isObligationsToBase || isProhibitionsToBase
}

func VerifyAdminPolicy(graphStore store.GraphStore) error {
	if err := graphStore.BeginTx(); err != nil {
		return err
	}

	if err := verifyAdminPolicy(graphStore); err != nil {
		_ = graphStore.Rollback()
		return err
	}

	return graphStore.Commit()
}

func verifyAdminPolicy(graphStore store.GraphStore) error {
	pcID := PMAdminPC.NodeID()
	pcName := PMAdminPC.NodeName()

	exists, err := graphStore.NodeExistsByID(pcID)
	if err != nil {
		return err
	}
	if !exists {
		if err := graphStore.CreateNode(pcID, pcName, node.PC); err != nil {
			return err
		}
	}

	if err := verifyOA(graphStore, PMAdminBaseOA, pcID); err != nil {
		return err
	}

	for _, adminPolicyNode := range allAdminPolicyNodes {
		if adminPolicyNode == PMAdminPC || adminPolicyNode == PMAdminBaseOA {
			continue
		}
		if err := verifyOA(graphStore, adminPolicyNode, PMAdminBaseOA.NodeID()); err != nil {
			return err
		}
	}

	return nil
}

func verifyOA(graphStore store.GraphStore, adminPolicyNode AdminPolicyNode, parent int64) error {
	oaID := adminPolicyNode.NodeID()
	oaName := adminPolicyNode.NodeName()

	exists, err := graphStore.NodeExistsByID(oaID)
	if err != nil {
		return err
	}
	if !exists {
		if err := graphStore.CreateNode(oaID, oaName, node.OA); err != nil {
			return err
		}
	}

	descendants, err := graphStore.GetAdjacentDescendants(oaID)
	if err != nil {
		return err
	}
	for _, descendant := range descendants {
		if descendant == parent {
			return nil
		}
	}

	return graphStore.CreateAssignment(oaID, parent)
}

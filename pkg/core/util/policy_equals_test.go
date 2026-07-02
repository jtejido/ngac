package util

import (
	"fmt"
	"reflect"
	"sort"
	"testing"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/common/prohibition"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query"
)

func AssertPolicyEquals(t *testing.T, a, b query.PolicyQuery) {
	t.Helper()

	aNodes, err := a.Graph().Search(commonnode.ANY, map[string]string{})
	if err != nil {
		t.Fatalf("a.Graph().Search(ANY) error = %v", err)
	}
	bNodes, err := b.Graph().Search(commonnode.ANY, map[string]string{})
	if err != nil {
		t.Fatalf("b.Graph().Search(ANY) error = %v", err)
	}
	sort.Slice(aNodes, func(i, j int) bool { return aNodes[i].GetID() < aNodes[j].GetID() })
	sort.Slice(bNodes, func(i, j int) bool { return bNodes[i].GetID() < bNodes[j].GetID() })
	if !reflect.DeepEqual(aNodes, bNodes) {
		t.Fatalf("nodes = %#v, want %#v", bNodes, aNodes)
	}

	for _, n := range aNodes {
		aAsc, _ := a.Graph().GetAdjacentAscendants(n.GetID())
		aDesc, _ := a.Graph().GetAdjacentDescendants(n.GetID())
		bAsc, _ := b.Graph().GetAdjacentAscendants(n.GetID())
		bDesc, _ := b.Graph().GetAdjacentDescendants(n.GetID())
		sort.Slice(aAsc, func(i, j int) bool { return aAsc[i] < aAsc[j] })
		sort.Slice(aDesc, func(i, j int) bool { return aDesc[i] < aDesc[j] })
		sort.Slice(bAsc, func(i, j int) bool { return bAsc[i] < bAsc[j] })
		sort.Slice(bDesc, func(i, j int) bool { return bDesc[i] < bDesc[j] })
		if !reflect.DeepEqual(aAsc, bAsc) {
			t.Fatalf("ascendants(%d) = %v, want %v", n.GetID(), bAsc, aAsc)
		}
		if !reflect.DeepEqual(aDesc, bDesc) {
			t.Fatalf("descendants(%d) = %v, want %v", n.GetID(), bDesc, aDesc)
		}

		aSource, _ := a.Graph().GetAssociationsWithSource(n.GetID())
		bSource, _ := b.Graph().GetAssociationsWithSource(n.GetID())
		if !reflect.DeepEqual(associationKeys(aSource), associationKeys(bSource)) {
			t.Fatalf("associations(%d) = %v, want %v", n.GetID(), associationKeys(bSource), associationKeys(aSource))
		}
	}

	aProhibitions, _ := a.Prohibitions().GetProhibitions()
	bProhibitions, _ := b.Prohibitions().GetProhibitions()
	sort.Slice(aProhibitions, func(i, j int) bool { return aProhibitions[i].Name < aProhibitions[j].Name })
	sort.Slice(bProhibitions, func(i, j int) bool { return bProhibitions[i].Name < bProhibitions[j].Name })
	if !reflect.DeepEqual(aProhibitions, bProhibitions) {
		t.Fatalf("prohibitions = %#v, want %#v", bProhibitions, aProhibitions)
	}

	aObligations, _ := a.Obligations().GetObligations()
	bObligations, _ := b.Obligations().GetObligations()
	sort.Slice(aObligations, func(i, j int) bool { return aObligations[i].Name() < aObligations[j].Name() })
	sort.Slice(bObligations, func(i, j int) bool { return bObligations[i].Name() < bObligations[j].Name() })
	if !reflect.DeepEqual(aObligations, bObligations) {
		t.Fatalf("obligations = %#v, want %#v", bObligations, aObligations)
	}

	aRights, _ := a.Operations().GetResourceAccessRights()
	bRights, _ := b.Operations().GetResourceAccessRights()
	if !reflect.DeepEqual(aRights, bRights) {
		t.Fatalf("resource access rights = %v, want %v", bRights, aRights)
	}

	aOps, _ := a.Operations().GetOperationNames()
	bOps, _ := b.Operations().GetOperationNames()
	sort.Strings(aOps)
	sort.Strings(bOps)
	if !reflect.DeepEqual(aOps, bOps) {
		t.Fatalf("operation names = %v, want %v", bOps, aOps)
	}
}

func associationKeys(associations []papgraph.Association) []string {
	out := make([]string, 0, len(associations))
	for _, association := range associations {
		out = append(out, associationKey(association))
	}
	sort.Strings(out)
	return out
}

func associationKey(association papgraph.Association) string {
	arset := association.AccessRightSet()
	ars := make([]string, 0, len(arset))
	for ar := range arset {
		ars = append(ars, ar)
	}
	sort.Strings(ars)
	return fmt.Sprintf("%d->%d:%s", association.Source(), association.Target(), joinStrings(ars))
}

func joinStrings(values []string) string {
	result := ""
	for i, value := range values {
		if i > 0 {
			result += ","
		}
		result += value
	}
	return result
}

func _unusedForParity(_ prohibition.Prohibition, _ obligation.Obligation, _ accessright.AccessRightSet) {
}

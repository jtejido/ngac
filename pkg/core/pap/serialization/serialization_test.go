package serialization_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	jsonser "github.com/jtejido/ngac/pkg/core/pap/serialization/json"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestSerialization(t *testing.T) {
	t.Run("testJSON", func(t *testing.T) {
		pap := newTestPAP(t)
		setupSamplePolicy(t, pap)

		serialized, err := pap.Serialize(jsonser.JSONSerializer{})
		if err != nil {
			t.Fatalf("Serialize(JSONSerializer) error = %v", err)
		}

		other := newTestPAP(t)
		if err := other.Deserialize(serialized, jsonser.JSONDeserializer{}); err != nil {
			t.Fatalf("Deserialize(JSONDeserializer) error = %v", err)
		}

		assertPolicyEquals(t, pap.Query(), other.Query())
	})

	t.Run("testSerializationWithAdminNodes", func(t *testing.T) {
		pap := newTestPAP(t)

		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		if err != nil {
			t.Fatalf("CreatePolicyClass() error = %v", err)
		}
		ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		if err != nil {
			t.Fatalf("CreateUserAttribute() error = %v", err)
		}
		if err := pap.Modify().Graph().Associate(ua1, admin.PMAdminBaseOA.NodeID(), accessright.New(accessright.AdminWildcard.String())); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}

		serialized, err := pap.Serialize(jsonser.JSONSerializer{})
		if err != nil {
			t.Fatalf("Serialize(JSONSerializer) error = %v", err)
		}

		other := newTestPAP(t)
		if err := other.Deserialize(serialized, jsonser.JSONDeserializer{}); err != nil {
			t.Fatalf("Deserialize(JSONDeserializer) error = %v", err)
		}

		assertPolicyEquals(t, pap.Query(), other.Query())
	})

	t.Run("testSerializationNodeProperties", func(t *testing.T) {
		pap := newTestPAP(t)

		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		if err != nil {
			t.Fatalf("CreatePolicyClass() error = %v", err)
		}
		ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		if err != nil {
			t.Fatalf("CreateUserAttribute() error = %v", err)
		}
		if err := pap.Modify().Graph().SetNodeProperties(ua1, map[string]string{"a": "b"}); err != nil {
			t.Fatalf("SetNodeProperties() error = %v", err)
		}

		serialized, err := pap.Serialize(jsonser.JSONSerializer{})
		if err != nil {
			t.Fatalf("Serialize(JSONSerializer) error = %v", err)
		}

		other := newTestPAP(t)
		if err := other.Deserialize(serialized, jsonser.JSONDeserializer{}); err != nil {
			t.Fatalf("Deserialize(JSONDeserializer) error = %v", err)
		}

		assertPolicyEquals(t, pap.Query(), other.Query())
	})

	t.Run("serializedJSONIsValid", func(t *testing.T) {
		pap := newTestPAP(t)
		setupSamplePolicy(t, pap)

		serialized, err := pap.Serialize(jsonser.JSONSerializer{})
		if err != nil {
			t.Fatalf("Serialize(JSONSerializer) error = %v", err)
		}

		var decoded map[string]any
		if err := json.Unmarshal([]byte(serialized), &decoded); err != nil {
			t.Fatalf("json.Unmarshal(serialized) error = %v", err)
		}
	})
}

func newTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func setupSamplePolicy(t *testing.T, pap *util.TestPAP) {
	t.Helper()

	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write", "execute")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}

	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	if err != nil {
		t.Fatalf("CreatePolicyClass(pc1) error = %v", err)
	}
	ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua1) error = %v", err)
	}
	ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateUserAttribute(ua2) error = %v", err)
	}
	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	if err != nil {
		t.Fatalf("CreateUser(u1) error = %v", err)
	}
	oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute(oa1) error = %v", err)
	}
	oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
	if err != nil {
		t.Fatalf("CreateObjectAttribute(oa2) error = %v", err)
	}
	o1, err := pap.Modify().Graph().CreateObject("o1", []int64{oa2})
	if err != nil {
		t.Fatalf("CreateObject(o1) error = %v", err)
	}

	if err := pap.Modify().Graph().SetNodeProperties(oa2, map[string]string{"team": "blue"}); err != nil {
		t.Fatalf("SetNodeProperties(oa2) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")); err != nil {
		t.Fatalf("Associate(ua1, oa1) error = %v", err)
	}
	if err := pap.Modify().Graph().Associate(ua2, oa2, accessright.New("execute")); err != nil {
		t.Fatalf("Associate(ua2, oa2) error = %v", err)
	}

	if err := pap.Modify().Prohibitions().CreateNodeProhibition(
		"deny-write",
		u1,
		accessright.New("write"),
		map[int64]struct{}{oa1: {}},
		map[int64]struct{}{o1: {}},
		false,
	); err != nil {
		t.Fatalf("CreateNodeProhibition() error = %v", err)
	}
	if err := pap.Modify().Prohibitions().CreateProcessProhibition(
		"deny-exec-proc",
		u1,
		"proc-1",
		accessright.New("execute"),
		map[int64]struct{}{oa2: {}},
		nil,
		true,
	); err != nil {
		t.Fatalf("CreateProcessProhibition() error = %v", err)
	}

	if err := pap.Modify().Obligations().CreateObligation(
		policyctx.UserNodeByID(u1),
		"obl1",
		event.NewEventPattern(struct{}{}, struct{}{}),
		response.NewObligationResponse("evtCtx", nil),
	); err != nil {
		t.Fatalf("CreateObligation() error = %v", err)
	}
}

func assertPolicyEquals(t *testing.T, want, got query.PolicyQuery) {
	t.Helper()

	wantNodes, err := want.Graph().Search(commonnode.ANY, map[string]string{})
	if err != nil {
		t.Fatalf("want.Graph().Search(ANY) error = %v", err)
	}
	gotNodes, err := got.Graph().Search(commonnode.ANY, map[string]string{})
	if err != nil {
		t.Fatalf("got.Graph().Search(ANY) error = %v", err)
	}
	sort.Slice(wantNodes, func(i, j int) bool { return wantNodes[i].GetID() < wantNodes[j].GetID() })
	sort.Slice(gotNodes, func(i, j int) bool { return gotNodes[i].GetID() < gotNodes[j].GetID() })
	if len(wantNodes) != len(gotNodes) {
		t.Fatalf("node count = %d, want %d", len(gotNodes), len(wantNodes))
	}

	for i := range wantNodes {
		if !reflect.DeepEqual(wantNodes[i], gotNodes[i]) {
			t.Fatalf("node[%d] = %#v, want %#v", i, gotNodes[i], wantNodes[i])
		}

		wantAsc, _ := want.Graph().GetAdjacentAscendants(wantNodes[i].GetID())
		wantDesc, _ := want.Graph().GetAdjacentDescendants(wantNodes[i].GetID())
		gotAsc, _ := got.Graph().GetAdjacentAscendants(gotNodes[i].GetID())
		gotDesc, _ := got.Graph().GetAdjacentDescendants(gotNodes[i].GetID())
		sort.Slice(wantAsc, func(a, b int) bool { return wantAsc[a] < wantAsc[b] })
		sort.Slice(wantDesc, func(a, b int) bool { return wantDesc[a] < wantDesc[b] })
		sort.Slice(gotAsc, func(a, b int) bool { return gotAsc[a] < gotAsc[b] })
		sort.Slice(gotDesc, func(a, b int) bool { return gotDesc[a] < gotDesc[b] })
		if !slices.Equal(wantAsc, gotAsc) {
			t.Fatalf("ascendants(%d) = %v, want %v", gotNodes[i].GetID(), gotAsc, wantAsc)
		}
		if !slices.Equal(wantDesc, gotDesc) {
			t.Fatalf("descendants(%d) = %v, want %v", gotNodes[i].GetID(), gotDesc, wantDesc)
		}

		wantAssocs, _ := want.Graph().GetAssociationsWithSource(wantNodes[i].GetID())
		gotAssocs, _ := got.Graph().GetAssociationsWithSource(gotNodes[i].GetID())
		if !reflect.DeepEqual(associationKeys(wantAssocs), associationKeys(gotAssocs)) {
			t.Fatalf("associations(%d) = %v, want %v", gotNodes[i].GetID(), associationKeys(gotAssocs), associationKeys(wantAssocs))
		}
	}

	wantProhibitions, err := want.Prohibitions().GetProhibitions()
	if err != nil {
		t.Fatalf("want.Prohibitions().GetProhibitions() error = %v", err)
	}
	gotProhibitions, err := got.Prohibitions().GetProhibitions()
	if err != nil {
		t.Fatalf("got.Prohibitions().GetProhibitions() error = %v", err)
	}
	sort.Slice(wantProhibitions, func(i, j int) bool { return wantProhibitions[i].Name < wantProhibitions[j].Name })
	sort.Slice(gotProhibitions, func(i, j int) bool { return gotProhibitions[i].Name < gotProhibitions[j].Name })
	if !reflect.DeepEqual(wantProhibitions, gotProhibitions) {
		t.Fatalf("prohibitions = %#v, want %#v", gotProhibitions, wantProhibitions)
	}

	wantObligations, err := want.Obligations().GetObligations()
	if err != nil {
		t.Fatalf("want.Obligations().GetObligations() error = %v", err)
	}
	gotObligations, err := got.Obligations().GetObligations()
	if err != nil {
		t.Fatalf("got.Obligations().GetObligations() error = %v", err)
	}
	sort.Slice(wantObligations, func(i, j int) bool { return wantObligations[i].Name() < wantObligations[j].Name() })
	sort.Slice(gotObligations, func(i, j int) bool { return gotObligations[i].Name() < gotObligations[j].Name() })
	if !obligationsEqual(wantObligations, gotObligations) {
		t.Fatalf("obligations = %#v, want %#v", gotObligations, wantObligations)
	}

	wantRights, err := want.Operations().GetResourceAccessRights()
	if err != nil {
		t.Fatalf("want.Operations().GetResourceAccessRights() error = %v", err)
	}
	gotRights, err := got.Operations().GetResourceAccessRights()
	if err != nil {
		t.Fatalf("got.Operations().GetResourceAccessRights() error = %v", err)
	}
	if !reflect.DeepEqual(sortedAccessRights(wantRights), sortedAccessRights(gotRights)) {
		t.Fatalf("resource access rights = %v, want %v", sortedAccessRights(gotRights), sortedAccessRights(wantRights))
	}
}

func associationKeys(assocs []papgraph.Association) []string {
	keys := make([]string, 0, len(assocs))
	for _, assoc := range assocs {
		keys = append(keys, associationKey(assoc))
	}
	sort.Strings(keys)
	return keys
}

func associationKey(assoc papgraph.Association) string {
	return assocKey(assoc.Source(), assoc.Target(), assoc.AccessRightSet())
}

func obligationsEqual(want, got []obligation.Obligation) bool {
	if len(want) != len(got) {
		return false
	}
	for i := range want {
		if want[i].Author() != got[i].Author() {
			return false
		}
		if want[i].Name() != got[i].Name() {
			return false
		}
		if !reflect.DeepEqual(want[i].EventPattern(), got[i].EventPattern()) {
			return false
		}
		if !reflect.DeepEqual(want[i].Response(), got[i].Response()) {
			return false
		}
	}
	return true
}

func sortedAccessRights(set accessright.AccessRightSet) []string {
	out := make([]string, 0, len(set))
	for accessRight := range set {
		out = append(out, accessRight)
	}
	sort.Strings(out)
	return out
}

func assocKey(source, target int64, arset accessright.AccessRightSet) string {
	return keyForInts(source, target) + ":" + strings.Join(sortedAccessRights(arset), ",")
}

func keyForInts(values ...int64) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.FormatInt(value, 10)
	}
	return strings.Join(parts, "->")
}

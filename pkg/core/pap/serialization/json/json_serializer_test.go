package json_test

import (
	stdjson "encoding/json"
	"testing"

	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	jsonser "github.com/jtejido/ngac/pkg/core/pap/serialization/json"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestJSONSerializer(t *testing.T) {
	t.Run("testSerializeDoesNotIncludeNullFields", func(t *testing.T) {
		pap := newJSONTestPAP(t)

		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		if err != nil {
			t.Fatalf("CreatePolicyClass() error = %v", err)
		}
		if _, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1}); err != nil {
			t.Fatalf("CreateObjectAttribute() error = %v", err)
		}

		serialized, err := pap.Serialize(jsonser.JSONSerializer{})
		if err != nil {
			t.Fatalf("Serialize(JSONSerializer) error = %v", err)
		}

		var decoded map[string]any
		if err := stdjson.Unmarshal([]byte(serialized), &decoded); err != nil {
			t.Fatalf("json.Unmarshal(serialized) error = %v", err)
		}

		if decoded["prohibitions"] != nil {
			t.Fatalf("prohibitions = %v, want nil", decoded["prohibitions"])
		}
		if decoded["obligations"] != nil {
			t.Fatalf("obligations = %v, want nil", decoded["obligations"])
		}
		if decoded["operations"] != nil {
			t.Fatalf("operations = %v, want nil", decoded["operations"])
		}
		if decoded["routines"] != nil {
			t.Fatalf("routines = %v, want nil", decoded["routines"])
		}

		graph, ok := decoded["graph"].(map[string]any)
		if !ok {
			t.Fatalf("graph = %#v, want object", decoded["graph"])
		}
		if graph["uas"] != nil {
			t.Fatalf("graph.uas = %v, want nil", graph["uas"])
		}
		if graph["users"] != nil {
			t.Fatalf("graph.users = %v, want nil", graph["users"])
		}
		if graph["objects"] != nil {
			t.Fatalf("graph.objects = %v, want nil", graph["objects"])
		}

		oas, ok := graph["oas"].([]any)
		if !ok || len(oas) != 1 {
			t.Fatalf("graph.oas = %#v, want single OA entry", graph["oas"])
		}
		firstOA, ok := oas[0].(map[string]any)
		if !ok {
			t.Fatalf("graph.oas[0] = %#v, want object", oas[0])
		}
		if firstOA["associations"] != nil {
			t.Fatalf("graph.oas[0].associations = %v, want nil", firstOA["associations"])
		}
	})

	t.Run("testObligationAuthorAlwaysSerializesAsId", func(t *testing.T) {
		pap := newJSONTestPAP(t)

		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		if err != nil {
			t.Fatalf("CreatePolicyClass() error = %v", err)
		}
		ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		if err != nil {
			t.Fatalf("CreateUserAttribute() error = %v", err)
		}
		u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		if err != nil {
			t.Fatalf("CreateUser() error = %v", err)
		}

		if err := pap.Modify().Obligations().CreateObligation(
			policyctx.UserNodeByID(u1),
			"obl-by-id",
			event.NewEventPattern(struct{}{}, struct{}{}),
			response.NewObligationResponse("ctx", nil),
		); err != nil {
			t.Fatalf("CreateObligation() error = %v", err)
		}

		serializer := jsonser.JSONSerializer{}
		policy, err := serializer.BuildJSONPolicy(pap.Query())
		if err != nil {
			t.Fatalf("BuildJSONPolicy() error = %v", err)
		}

		if len(policy.Obligations) != 1 {
			t.Fatalf("len(obligations) = %d, want 1", len(policy.Obligations))
		}
		if policy.Obligations[0].Author != u1 {
			t.Fatalf("author = %d, want %d", policy.Obligations[0].Author, u1)
		}
	})

	t.Run("testSerializeRoundTripWithObligationsAndProhibitions", func(t *testing.T) {
		pap := newJSONTestPAP(t)

		if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")); err != nil {
			t.Fatalf("SetResourceAccessRights() error = %v", err)
		}
		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		if err != nil {
			t.Fatalf("CreatePolicyClass() error = %v", err)
		}
		ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
		if err != nil {
			t.Fatalf("CreateUserAttribute() error = %v", err)
		}
		u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
		if err != nil {
			t.Fatalf("CreateUser() error = %v", err)
		}
		oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		if err != nil {
			t.Fatalf("CreateObjectAttribute() error = %v", err)
		}
		if err := pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")); err != nil {
			t.Fatalf("Associate() error = %v", err)
		}
		if err := pap.Modify().Prohibitions().CreateNodeProhibition(
			"deny-read",
			u1,
			accessright.New("read"),
			map[int64]struct{}{oa1: {}},
			nil,
			false,
		); err != nil {
			t.Fatalf("CreateNodeProhibition() error = %v", err)
		}
		if err := pap.Modify().Obligations().CreateObligation(
			policyctx.UserNodeByID(u1),
			"obl1",
			event.NewEventPattern(struct{}{}, struct{}{}),
			response.NewObligationResponse("ctx", nil),
		); err != nil {
			t.Fatalf("CreateObligation() error = %v", err)
		}

		serialized, err := pap.Serialize(jsonser.JSONSerializer{})
		if err != nil {
			t.Fatalf("Serialize(JSONSerializer) error = %v", err)
		}

		other := newJSONTestPAP(t)
		if err := other.Deserialize(serialized, jsonser.JSONDeserializer{}); err != nil {
			t.Fatalf("Deserialize(JSONDeserializer) error = %v", err)
		}

		got, err := other.Query().Obligations().GetObligation("obl1")
		if err != nil {
			t.Fatalf("GetObligation(obl1) error = %v", err)
		}
		if got.Author() != policyctx.UserNodeByID(u1) {
			t.Fatalf("author = %v, want %v", got.Author(), policyctx.UserNodeByID(u1))
		}
	})
}

func newJSONTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

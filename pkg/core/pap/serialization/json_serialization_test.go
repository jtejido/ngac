package serialization_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	jsonser "github.com/jtejido/ngac/pkg/core/pap/serialization/json"
)

func TestJSONSerializationDoesNotThrowNPE(t *testing.T) {
	policies := []jsonser.JSONPolicy{
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{PCs: []jsonser.JSONNode{}, UAs: []jsonser.JSONNode{}, OAs: []jsonser.JSONNode{}, Users: []jsonser.JSONNode{}, Objects: []jsonser.JSONNode{}}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{UAs: []jsonser.JSONNode{}, OAs: []jsonser.JSONNode{}, Users: []jsonser.JSONNode{}, Objects: []jsonser.JSONNode{}}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{PCs: []jsonser.JSONNode{}, OAs: []jsonser.JSONNode{}, Users: []jsonser.JSONNode{}, Objects: []jsonser.JSONNode{}}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{PCs: []jsonser.JSONNode{}, UAs: []jsonser.JSONNode{}, Users: []jsonser.JSONNode{}, Objects: []jsonser.JSONNode{}}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{PCs: []jsonser.JSONNode{}, UAs: []jsonser.JSONNode{}, OAs: []jsonser.JSONNode{}, Objects: []jsonser.JSONNode{}}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{PCs: []jsonser.JSONNode{}, UAs: []jsonser.JSONNode{}, OAs: []jsonser.JSONNode{}, Users: []jsonser.JSONNode{}}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{Resource: []string{}, Routine: []string{}, Query: []string{}, Function: []string{}}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{Admin: []string{}, Routine: []string{}, Query: []string{}, Function: []string{}}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{Admin: []string{}, Resource: []string{}, Query: []string{}, Function: []string{}}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{Admin: []string{}, Resource: []string{}, Routine: []string{}, Function: []string{}}},
		{ResourceAccessRights: []string{}, Graph: &jsonser.JSONGraph{}, Prohibitions: []jsonser.JSONProhibition{}, Obligations: []jsonser.JSONObligation{}, Operations: &jsonser.JSONOperations{Admin: []string{}, Resource: []string{}, Routine: []string{}, Query: []string{}}},
	}

	for i, policy := range policies {
		pap, err := coremempap.New()
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}
		if err := pap.Deserialize(policy.String(), jsonser.JSONDeserializer{}); err != nil {
			t.Fatalf("policy[%d] Deserialize() error = %v", i, err)
		}
	}
}

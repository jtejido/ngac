package bootstrap

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	jsonser "github.com/jtejido/ngac/pkg/core/pap/serialization/json"
)

type JSONBootstrapper struct {
	json string
}

func NewJSONBootstrapper(input string) JSONBootstrapper {
	return JSONBootstrapper{json: input}
}

func (b JSONBootstrapper) Bootstrap(pm modification.PolicyMachine) error {
	papInstance, err := runtimePAP(pm)
	if err != nil {
		return err
	}
	return papInstance.Deserialize(b.json, jsonser.JSONDeserializer{})
}

var _ PolicyBootstrapper = JSONBootstrapper{}

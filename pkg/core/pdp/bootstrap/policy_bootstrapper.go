package bootstrap

import "github.com/jtejido/ngac/pkg/core/pap/modification"

type PolicyBootstrapper interface {
	Bootstrap(pap modification.PolicyMachine) error
}

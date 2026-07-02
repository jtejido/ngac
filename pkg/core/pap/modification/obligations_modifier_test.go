package modification_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
)

func TestObligationsModifier(t *testing.T) {
	testsuite.RunObligationsModifierBehaviorTests(t, func(t *testing.T) *corepap.PAP {
		return newGraphModifierPAP(t).CorePAP()
	})
}

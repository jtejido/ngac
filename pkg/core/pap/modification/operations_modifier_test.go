package modification_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/impl/testsuite"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
)

func TestOperationsModifier(t *testing.T) {
	testsuite.RunOperationsModifierBehaviorTests(t, func(t *testing.T) *corepap.PAP {
		return newGraphModifierPAP(t).CorePAP()
	})
}

package explain

import (
	commonprohibition "github.com/jtejido/ngac/pkg/core/common/prohibition"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type Explain struct {
	privileges       accessright.AccessRightSet
	policyClasses    []PolicyClassExplain
	deniedPrivileges accessright.AccessRightSet
	prohibitions     []commonprohibition.Prohibition
}

func NewExplain(privileges accessright.AccessRightSet, policyClasses []PolicyClassExplain, deniedPrivileges accessright.AccessRightSet, prohibitions []commonprohibition.Prohibition) Explain {
	pcs := make([]PolicyClassExplain, len(policyClasses))
	copy(pcs, policyClasses)
	pros := make([]commonprohibition.Prohibition, len(prohibitions))
	copy(pros, prohibitions)
	if privileges == nil {
		privileges = accessright.New()
	}
	if deniedPrivileges == nil {
		deniedPrivileges = accessright.New()
	}
	return Explain{
		privileges:       privileges.Clone(),
		policyClasses:    pcs,
		deniedPrivileges: deniedPrivileges.Clone(),
		prohibitions:     pros,
	}
}

func (e Explain) Privileges() accessright.AccessRightSet { return e.privileges.Clone() }

func (e Explain) PolicyClasses() []PolicyClassExplain {
	out := make([]PolicyClassExplain, len(e.policyClasses))
	copy(out, e.policyClasses)
	return out
}

func (e Explain) DeniedPrivileges() accessright.AccessRightSet { return e.deniedPrivileges.Clone() }

func (e Explain) Prohibitions() []commonprohibition.Prohibition {
	out := make([]commonprohibition.Prohibition, len(e.prohibitions))
	copy(out, e.prohibitions)
	return out
}

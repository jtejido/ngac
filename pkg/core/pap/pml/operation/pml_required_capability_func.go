package operation

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type PMLRequiredCapabilityFunc struct {
	statementBlock statement.PMLStatementBlock
}

func NewPMLRequiredCapabilityFunc(statementBlock statement.PMLStatementBlock) PMLRequiredCapabilityFunc {
	return PMLRequiredCapabilityFunc{statementBlock: statementBlock}
}

func (f PMLRequiredCapabilityFunc) GetRequiredPrivileges() []reqcap.RequiredPrivilege {
	return []reqcap.RequiredPrivilege{}
}

func (f PMLRequiredCapabilityFunc) IsSatisfied(p modification.PolicyMachine, userCtx policyctx.UserContext, args arg.Args) (bool, error) {
	papInstance, ok := p.(pap.Runtime)
	if !ok {
		return false, fmt.Errorf("invalid policy machine %T", p)
	}
	if NewRequiredCapabilityRuntimeHook == nil {
		return false, fmt.Errorf("required capability runtime hook not configured")
	}

	runtime, err := NewRequiredCapabilityRuntimeHook(userCtx, papInstance)
	if err != nil {
		return false, err
	}

	for name, value := range args.ToMap() {
		runtime.SetVariable(name, value)
	}

	if _, err := f.statementBlock.Execute(runtime.Ctx, papInstance); err != nil {
		return false, nil
	}
	return true, nil
}

func (f PMLRequiredCapabilityFunc) ToFormattedString(indentLevel int) string {
	return fmt.Sprintf("@ReqCap(%s)", f.statementBlock.ToFormattedString(indentLevel))
}

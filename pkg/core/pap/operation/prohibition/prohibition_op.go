package prohibition

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
)

var (
	NodeIDParam        = param.NewNodeIDFormalParameter("node_id").FormalParameter
	InclusionSetParam  = param.NewNodeIDListFormalParameter("inclusion_set").FormalParameter
	ExclusionSetParam  = param.NewNodeIDListFormalParameter("exclusion_set").FormalParameter
	IsConjunctiveParam = param.NewFormalParameter("is_conjunctive", typepkg.BOOLEAN_TYPE)
)

type ProhibitionOp struct{ operation.AdminOperation }

func newProhibitionOp(name string, parameters []param.FormalParameter, requiredCapabilities ...reqcap.RequiredCapability) ProhibitionOp {
	return ProhibitionOp{AdminOperation: operation.NewAdminOperation(name, typepkg.VOID_TYPE, parameters, requiredCapabilities)}
}

func toInt64Slice(v any) []int64 {
	switch s := v.(type) {
	case []int64:
		return append([]int64{}, s...)
	case []any:
		out := make([]int64, 0, len(s))
		for _, item := range s {
			if id, ok := item.(int64); ok {
				out = append(out, id)
			}
		}
		return out
	default:
		return nil
	}
}

func toStringSlice(v any) []string {
	switch s := v.(type) {
	case []string:
		return append([]string{}, s...)
	case []any:
		out := make([]string, 0, len(s))
		for _, item := range s {
			if str, ok := item.(string); ok {
				out = append(out, str)
			}
		}
		return out
	default:
		return nil
	}
}

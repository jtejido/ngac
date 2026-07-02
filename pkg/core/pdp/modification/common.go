package modification

import (
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type OperationExecutor func(op operation.Op, rawArgs map[string]any) (any, error)

func idsFromSet(in map[int64]struct{}) []int64 {
	if len(in) == 0 {
		return []int64{}
	}
	out := make([]int64, 0, len(in))
	for id := range in {
		out = append(out, id)
	}
	return out
}

func setToSlice(in accessright.AccessRightSet) []string {
	if len(in) == 0 {
		return []string{}
	}
	out := make([]string, 0, len(in))
	for ar := range in {
		out = append(out, ar)
	}
	return out
}

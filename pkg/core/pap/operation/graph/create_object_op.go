package graph

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
)

func init() {
	operation.RegisterAdminOperation(NewCreateObjectOp())
}

func NewCreateObjectOp() CreateNodeOp {
	return newCreateNodeOp("create_object", func(p modification.PolicyMachine, name string, descs []int64) (int64, error) {
		return p.Modify().Graph().CreateObject(name, descs)
	})
}

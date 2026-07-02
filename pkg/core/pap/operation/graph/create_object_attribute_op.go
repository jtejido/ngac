package graph

import (
	"github.com/jtejido/ngac/pkg/core/pap/modification"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
)

func init() {
	operation.RegisterAdminOperation(NewCreateObjectAttributeOp())
}

func NewCreateObjectAttributeOp() CreateNodeOp {
	return newCreateNodeOp("create_object_attribute", func(p modification.PolicyMachine, name string, descs []int64) (int64, error) {
		return p.Modify().Graph().CreateObjectAttribute(name, descs)
	})
}

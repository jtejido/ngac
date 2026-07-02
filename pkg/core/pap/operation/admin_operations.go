package operation

import "github.com/jtejido/ngac/pkg/core/common/exception"
import "github.com/jtejido/ngac/pkg/core/pap/opreg"

var (
	ADMIN_OPERATIONS []Op
	ADMIN_OP_NAMES   = map[string]struct{}{}
)

func RegisterAdminOperation(op Op) {
	opreg.RegisterAdminOperation(op)
	ADMIN_OPERATIONS = append(ADMIN_OPERATIONS, op)
	ADMIN_OP_NAMES[op.GetName()] = struct{}{}
}

func IsAdminOperation(opName string) bool {
	return opreg.IsAdminOperation(opName)
}

func GetAdminOperation(opName string) (Op, error) {
	if op, ok := opreg.GetAdminOperation(opName); ok {
		if typed, ok := op.(Op); ok {
			return typed, nil
		}
	}
	return nil, exception.NewAdminOperationDoesNotExistException(opName)
}

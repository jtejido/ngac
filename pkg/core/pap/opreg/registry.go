package opreg

type namedOperation interface {
	GetName() string
}

var (
	adminOperations []any
	adminOpNames    = map[string]struct{}{}
)

func RegisterAdminOperation(op any) {
	named, ok := op.(namedOperation)
	if !ok {
		return
	}
	adminOperations = append(adminOperations, op)
	adminOpNames[named.GetName()] = struct{}{}
}

func IsAdminOperation(name string) bool {
	_, ok := adminOpNames[name]
	return ok
}

func GetAdminOperation(name string) (any, bool) {
	for _, op := range adminOperations {
		named, ok := op.(namedOperation)
		if ok && named.GetName() == name {
			return op, true
		}
	}
	return nil, false
}

func GetAdminOperations() []any {
	out := make([]any, len(adminOperations))
	copy(out, adminOperations)
	return out
}

func GetAdminOperationNames() []string {
	out := make([]string, 0, len(adminOpNames))
	for name := range adminOpNames {
		out = append(out, name)
	}
	return out
}

package statement

import "fmt"

type PMLStatement interface {
	PMLStatementSerializable
	fmt.Stringer
	Execute(ctx any, pap any) (any, error)
}

func Indent(indentLevel int) string {
	const indent = "    "
	out := ""
	for i := 0; i < indentLevel; i++ {
		out += indent
	}
	return out
}

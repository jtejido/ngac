package typepkg

import (
	"fmt"

	operatortype "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
)

func ToPMLString(typ operatortype.Type) string {
	switch t := typ.(type) {
	case operatortype.BooleanType:
		return "bool"
	case operatortype.ListType:
		return "[]" + ToPMLString(t.ElementType())
	case operatortype.LongType:
		return "int64"
	case operatortype.MapType:
		return "map[" + ToPMLString(t.KeyType()) + "]" + ToPMLString(t.ValueType())
	case operatortype.AnyType:
		return "any"
	case operatortype.StringType:
		return "string"
	case operatortype.VoidType:
		return "void"
	default:
		panic(fmt.Sprintf("%v is not a supported type in PML", typ))
	}
}

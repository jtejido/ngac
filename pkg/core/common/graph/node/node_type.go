package node

import (
	"github.com/jtejido/ngac/pkg/core/common/exception"
)

type NodeType int

const (
	OA NodeType = iota
	UA
	U
	O
	PC
	ANY
)

func (t NodeType) String() string {
	switch t {
	case OA:
		return "OA"
	case UA:
		return "UA"
	case U:
		return "U"
	case O:
		return "O"
	case PC:
		return "PC"
	case ANY:
		return "ANY"
	default:
		panic("unexpected node type")
	}
}

func ToNodeType(nodeType string) (NodeType, error) {
	switch nodeType {
	case "OA", "oa":
		return OA, nil
	case "UA", "ua":
		return UA, nil
	case "U", "u":
		return U, nil
	case "O", "o":
		return O, nil
	case "PC", "pc":
		return PC, nil
	case "":
		return 0, exception.NewUnknownTypeException("")
	default:
		return 0, exception.NewUnknownTypeException(nodeType)
	}
}

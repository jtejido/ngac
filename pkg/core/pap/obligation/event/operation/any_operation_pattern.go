package operation

type AnyOperationPattern struct {
	OperationPattern
}

func NewAnyOperationPattern() AnyOperationPattern {
	return AnyOperationPattern{}
}

func (p AnyOperationPattern) ToFormattedString(_ int) string {
	return "any operation"
}

func (p AnyOperationPattern) String() string {
	return p.ToFormattedString(0)
}

package typepkg

var (
	STRING_TYPE  Type = StringType{baseType: baseType{name: "string"}}
	LONG_TYPE    Type = LongType{baseType: baseType{name: "long"}}
	BOOLEAN_TYPE Type = BooleanType{baseType: baseType{name: "boolean"}}
	ANY_TYPE     Type = AnyType{baseType: baseType{name: "any"}}
	VOID_TYPE    Type = VoidType{baseType: baseType{name: "void"}}
)

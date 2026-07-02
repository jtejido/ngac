package typepkg

import (
	operatortype "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	antlrpml "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
)

func ResolveFromParserCtx(ctx antlrpml.IVariableTypeContext) operatortype.Type {
	switch typed := ctx.(type) {
	case *antlrpml.StringTypeContext:
		return operatortype.STRING_TYPE
	case *antlrpml.BooleanTypeContext:
		return operatortype.BOOLEAN_TYPE
	case *antlrpml.Int64TypeContext:
		return operatortype.LONG_TYPE
	case *antlrpml.ArrayVarTypeContext:
		return operatortype.ListOf(ResolveFromParserCtx(typed.ArrayType().VariableType()))
	case *antlrpml.MapVarTypeContext:
		return operatortype.MapOf(
			ResolveFromParserCtx(typed.MapType().GetKeyType()),
			ResolveFromParserCtx(typed.MapType().GetValueType()),
		)
	default:
		return operatortype.ANY_TYPE
	}
}

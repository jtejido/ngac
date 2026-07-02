package visitor

import (
	"fmt"
	"strconv"
	"strings"

	antlr4 "github.com/antlr4-go/antlr/v4"
	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	referenceexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/reference"
	pmltype "github.com/jtejido/ngac/pkg/core/pap/pml/type"
)

type ExpressionVisitor struct {
	PMLBaseVisitor
}

func NewExpressionVisitor(visitorCtx *pmlcontext.VisitorContext) ExpressionVisitor {
	return ExpressionVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func CompileExpression(visitorCtx *pmlcontext.VisitorContext, ctx pmlantlr.IExpressionContext) (expression.Expression, error) {
	return NewExpressionVisitor(visitorCtx).Visit(ctx)
}

func CompileExpressionExpected(visitorCtx *pmlcontext.VisitorContext, ctx pmlantlr.IExpressionContext, expectedType typepkg.Type) (expression.Expression, error) {
	compiled, err := CompileExpression(visitorCtx, ctx)
	if err != nil {
		return nil, err
	}

	resultType := compiled.Type()
	if expectedType.Equals(typepkg.ANY_TYPE) || resultType.Equals(expectedType) || resultType.Name() == expectedType.Name() {
		return compiled, nil
	}

	if resultType.Equals(typepkg.ANY_TYPE) || resultType.IsCastableTo(expectedType) {
		return expressionWrapper{wrapped: compiled, expectedType: expectedType}, nil
	}

	return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx.(antlr4.ParserRuleContext), pmlexception.NewUnexpectedExpressionTypeException(resultType, expectedType).Error())
}

func CompileOperationInvoke(visitorCtx *pmlcontext.VisitorContext, ctx pmlantlr.IOperationInvokeContext, expectedType typepkg.Type) (expression.Expression, error) {
	compiled, err := NewExpressionVisitor(visitorCtx).visitOperationInvoke(ctx.(*pmlantlr.OperationInvokeContext))
	if err != nil {
		return nil, err
	}
	return compiled.AsType(expectedType)
}

func CompileExpressionFromString(visitorCtx *pmlcontext.VisitorContext, input string, expectedType typepkg.Type) (expression.Expression, error) {
	handler := &syntaxErrorCollector{}

	lexer := pmlantlr.NewPMLLexer(antlr4.NewInputStream(input))
	lexer.RemoveErrorListeners()
	lexer.AddErrorListener(handler)

	tokens := antlr4.NewCommonTokenStream(lexer, 0)
	parser := pmlantlr.NewPMLParser(tokens)
	parser.RemoveErrorListeners()
	parser.AddErrorListener(handler)

	exprCtx := parser.Expression()
	if len(handler.Errors()) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(handler.Errors())
	}

	return CompileExpressionExpected(visitorCtx, exprCtx, expectedType)
}

func (v ExpressionVisitor) Visit(ctx pmlantlr.IExpressionContext) (expression.Expression, error) {
	switch typed := ctx.(type) {
	case *pmlantlr.NegateExpressionContext:
		return v.visitNegateExpression(typed)
	case *pmlantlr.LogicalAndExpressionContext:
		return v.visitLogicalAndExpression(typed)
	case *pmlantlr.LogicalOrExpressionContext:
		return v.visitLogicalOrExpression(typed)
	case *pmlantlr.PlusExpressionContext:
		return v.visitPlusExpression(typed)
	case *pmlantlr.OperationInvokeExpressionContext:
		return v.visitOperationInvoke(typed.OperationInvoke().(*pmlantlr.OperationInvokeContext))
	case *pmlantlr.VariableReferenceExpressionContext:
		return v.visitVariableReference(typed.VariableReference().(*pmlantlr.VariableReferenceContext))
	case *pmlantlr.LiteralExpressionContext:
		return v.visitLiteral(typed.Literal())
	case *pmlantlr.ParenExpressionContext:
		return v.visitParenExpression(typed)
	case *pmlantlr.IndexExpressionContext:
		return v.visitIndexExpression(typed)
	case *pmlantlr.EqualsExpressionContext:
		return v.visitEqualsExpression(typed)
	default:
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx.(antlr4.ParserRuleContext), "unsupported expression")
	}
}

func (v ExpressionVisitor) visitNegateExpression(ctx *pmlantlr.NegateExpressionContext) (expression.Expression, error) {
	expr, err := CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.BOOLEAN_TYPE)
	if err != nil {
		return nil, err
	}
	return expression.NewNegatedExpression(expr), nil
}

func (v ExpressionVisitor) visitLogicalAndExpression(ctx *pmlantlr.LogicalAndExpressionContext) (expression.Expression, error) {
	left, err := CompileExpressionExpected(v.visitorCtx, ctx.GetLeft(), typepkg.BOOLEAN_TYPE)
	if err != nil {
		return nil, err
	}
	right, err := CompileExpressionExpected(v.visitorCtx, ctx.GetRight(), typepkg.BOOLEAN_TYPE)
	if err != nil {
		return nil, err
	}
	return expression.NewLogicalExpression(left, right, true), nil
}

func (v ExpressionVisitor) visitLogicalOrExpression(ctx *pmlantlr.LogicalOrExpressionContext) (expression.Expression, error) {
	left, err := CompileExpressionExpected(v.visitorCtx, ctx.GetLeft(), typepkg.BOOLEAN_TYPE)
	if err != nil {
		return nil, err
	}
	right, err := CompileExpressionExpected(v.visitorCtx, ctx.GetRight(), typepkg.BOOLEAN_TYPE)
	if err != nil {
		return nil, err
	}
	return expression.NewLogicalExpression(left, right, false), nil
}

func (v ExpressionVisitor) visitPlusExpression(ctx *pmlantlr.PlusExpressionContext) (expression.Expression, error) {
	left, err := CompileExpressionExpected(v.visitorCtx, ctx.GetLeft(), typepkg.STRING_TYPE)
	if err != nil {
		return nil, err
	}
	right, err := CompileExpressionExpected(v.visitorCtx, ctx.GetRight(), typepkg.STRING_TYPE)
	if err != nil {
		return nil, err
	}
	return expression.NewPlusExpression(left, right), nil
}

func (v ExpressionVisitor) visitOperationInvoke(ctx *pmlantlr.OperationInvokeContext) (expression.Expression, error) {
	funcName := ctx.ID().GetText()

	op, err := v.visitorCtx.Scope().GetOperation(funcName)
	if err != nil {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
	}

	argExprs := map[string]expression.Expression{}
	providedArgNames := make([]string, 0)
	var argErrors []compilererror.CompileError
	for _, argCtx := range ctx.OperationInvokeArgs().(*pmlantlr.OperationInvokeArgsContext).AllOperationInvokeArg() {
		invokeArg := argCtx.(*pmlantlr.OperationInvokeArgContext)
		paramName := invokeArg.ID().GetText()

		formalParam, ferr := validateFormalParameter(invokeArg, op.Name(), paramName, op.FormalParameters())
		if ferr != nil {
			argErrors = append(argErrors, compilererror.FromParserRuleContext(invokeArg, ferr.Error()))
			continue
		}
		normalizedParamName := formalParam.Name()

		if _, exists := argExprs[normalizedParamName]; exists {
			argErrors = append(argErrors, compilererror.FromParserRuleContext(invokeArg, "duplicate argument '"+paramName+"' for operation '"+funcName+"'"))
			continue
		}

		expr, cerr := CompileExpressionExpected(v.visitorCtx, invokeArg.Expression(), formalParam.Type())
		if cerr != nil {
			if compErr, ok := cerr.(*pmlexception.PMLCompilationRuntimeException); ok {
				argErrors = append(argErrors, compErr.Errors()...)
			} else {
				argErrors = append(argErrors, compilererror.FromParserRuleContext(invokeArg, cerr.Error()))
			}
			continue
		}
		argExprs[normalizedParamName] = expr
		providedArgNames = append(providedArgNames, normalizedParamName)
	}

	if len(argErrors) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(argErrors)
	}

	requiredFormal := map[string]struct{}{}
	requiredFormalNames := make([]string, 0)
	for _, formal := range op.RequiredFormalParameters() {
		requiredFormal[formal.Name()] = struct{}{}
		requiredFormalNames = append(requiredFormalNames, formal.Name())
	}
	for argName := range argExprs {
		delete(requiredFormal, argName)
	}
	if len(requiredFormal) > 0 {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(
			ctx,
			fmt.Sprintf(
				"required formal parameters: [%s], got: [%s]",
				strings.Join(requiredFormalNames, ", "),
				strings.Join(providedArgNames, ", "),
			),
		)
	}

	return expression.NewOperationInvokeExpression(funcName, argExprs, op.ReturnType()), nil
}

func validateFormalParameter(ctx antlr4.ParserRuleContext, opName, name string, formalParams []param.FormalParameter) (param.FormalParameter, error) {
	for _, formalParam := range formalParams {
		if formalParam.Name() == name || matchesParameterAlias(opName, formalParam.Name(), name) {
			return formalParam, nil
		}
	}
	return param.FormalParameter{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "unknown parameter '"+name+"' for operation '"+opName+"'")
}

func matchesParameterAlias(opName, formalName, providedName string) bool {
	if opName == "id" && formalName == "node_name" && providedName == "name" {
		return true
	}
	return false
}

func (v ExpressionVisitor) visitVariableReference(ctx *pmlantlr.VariableReferenceContext) (expression.Expression, error) {
	varName := ctx.ID().GetText()
	variable, err := v.visitorCtx.Scope().GetVariable(varName)
	if err != nil {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
	}
	return referenceexpr.NewVariableReferenceExpression(varName, variable.Type()), nil
}

func (v ExpressionVisitor) visitParenExpression(ctx *pmlantlr.ParenExpressionContext) (expression.Expression, error) {
	expr, err := CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}
	return expression.NewParenExpression(expr), nil
}

func (v ExpressionVisitor) visitEqualsExpression(ctx *pmlantlr.EqualsExpressionContext) (expression.Expression, error) {
	left, err := CompileExpressionExpected(v.visitorCtx, ctx.GetLeft(), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}
	right, err := CompileExpressionExpected(v.visitorCtx, ctx.GetRight(), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}
	return expression.NewEqualsExpression(left, right, ctx.EQUALS() != nil), nil
}

func (v ExpressionVisitor) visitIndexExpression(ctx *pmlantlr.IndexExpressionContext) (expression.Expression, error) {
	baseExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.Expression(), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}

	switch indexCtx := ctx.Index().(type) {
	case *pmlantlr.BracketIndexContext:
		return v.createBracketIndexExpression(baseExpr, indexCtx)
	case *pmlantlr.DotIndexContext:
		return v.createDotIndexExpression(baseExpr, indexCtx)
	default:
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "unknown index type")
	}
}

func (v ExpressionVisitor) visitLiteral(ctx pmlantlr.ILiteralContext) (expression.Expression, error) {
	switch typed := ctx.(type) {
	case *pmlantlr.StringLiteralContext:
		return literalexpr.NewStringLiteralExpression(removeQuotes(typed.StringLit().(*pmlantlr.StringLitContext))), nil
	case *pmlantlr.Int64LiteralContext:
		parsed, err := strconv.ParseInt(typed.Int64Lit().GetText(), 10, 64)
		if err != nil {
			return nil, err
		}
		return literalexpr.NewInt64LiteralExpression(parsed), nil
	case *pmlantlr.BoolLiteralContext:
		return literalexpr.NewBoolLiteralExpression(typed.GetText() == "true"), nil
	case *pmlantlr.ArrayLiteralContext:
		return v.visitArrayLiteral(typed)
	case *pmlantlr.MapLiteralContext:
		return v.visitMapLiteral(typed)
	default:
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx.(antlr4.ParserRuleContext), "unsupported literal")
	}
}

func (v ExpressionVisitor) visitArrayLiteral(ctx *pmlantlr.ArrayLiteralContext) (expression.Expression, error) {
	arrayLit := ctx.ArrayLit().(*pmlantlr.ArrayLitContext)
	exprList := arrayLit.ExpressionList()
	if exprList == nil {
		return literalexpr.NewArrayLiteralExpression([]expression.Expression{}, typepkg.ANY_TYPE), nil
	}

	elementType := typepkg.Type(nil)
	elements := make([]expression.Expression, 0, len(exprList.(*pmlantlr.ExpressionListContext).AllExpression()))
	for _, elemCtx := range exprList.(*pmlantlr.ExpressionListContext).AllExpression() {
		elemExpr, err := CompileExpression(v.visitorCtx, elemCtx)
		if err != nil {
			return nil, err
		}
		elements = append(elements, elemExpr)
		if elementType == nil {
			elementType = elemExpr.Type()
		} else if !elementType.Equals(elemExpr.Type()) {
			elementType = typepkg.ANY_TYPE
		}
	}
	if elementType == nil {
		elementType = typepkg.ANY_TYPE
	}
	return literalexpr.NewArrayLiteralExpression(elements, elementType), nil
}

func (v ExpressionVisitor) visitMapLiteral(ctx *pmlantlr.MapLiteralContext) (expression.Expression, error) {
	mapLit := ctx.MapLit().(*pmlantlr.MapLitContext)
	if len(mapLit.AllElement()) == 0 {
		return literalexpr.NewMapLiteralExpressionFromEntries([]literalexpr.MapLiteralEntry{}, typepkg.ANY_TYPE, typepkg.ANY_TYPE), nil
	}

	var keyType typepkg.Type
	var valueType typepkg.Type
	entries := make([]literalexpr.MapLiteralEntry, 0, len(mapLit.AllElement()))
	for _, elemCtx := range mapLit.AllElement() {
		elementCtx := elemCtx.(*pmlantlr.ElementContext)
		keyExpr, err := CompileExpression(v.visitorCtx, elementCtx.GetKey())
		if err != nil {
			return nil, err
		}
		valueExpr, err := CompileExpression(v.visitorCtx, elementCtx.GetValue())
		if err != nil {
			return nil, err
		}
		entries = append(entries, literalexpr.NewMapLiteralEntry(keyExpr, valueExpr))

		if keyType == nil {
			keyType = keyExpr.Type()
		} else if !keyType.Equals(keyExpr.Type()) {
			keyType = typepkg.ANY_TYPE
		}
		if valueType == nil {
			valueType = valueExpr.Type()
		} else if !valueType.Equals(valueExpr.Type()) {
			valueType = typepkg.ANY_TYPE
		}
	}
	if keyType == nil {
		keyType = typepkg.ANY_TYPE
	}
	if valueType == nil {
		valueType = typepkg.ANY_TYPE
	}
	return literalexpr.NewMapLiteralExpressionFromEntries(entries, keyType, valueType), nil
}

func (v ExpressionVisitor) createDotIndexExpression(baseExpr expression.Expression, ctx *pmlantlr.DotIndexContext) (expression.Expression, error) {
	mapType, err := validateMapType(baseExpr.Type(), ctx)
	if err != nil {
		return nil, err
	}
	if !mapType.KeyType().IsCastableTo(typepkg.STRING_TYPE) && mapType.KeyType().Name() != typepkg.STRING_TYPE.Name() {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, pmlexception.NewUnexpectedExpressionTypeException(mapType.KeyType(), typepkg.STRING_TYPE).Error())
	}
	return referenceexpr.NewDotIndexExpression(baseExpr, ctx.IdIndex().GetText(), mapType.ValueType()), nil
}

func (v ExpressionVisitor) createBracketIndexExpression(baseExpr expression.Expression, ctx *pmlantlr.BracketIndexContext) (expression.Expression, error) {
	indexExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetKey(), typepkg.ANY_TYPE)
	if err != nil {
		return nil, err
	}
	mapType, err := validateMapType(baseExpr.Type(), ctx)
	if err != nil {
		return nil, err
	}
	if !mapType.KeyType().IsCastableTo(indexExpr.Type()) && mapType.KeyType().Name() != indexExpr.Type().Name() {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, pmlexception.NewUnexpectedExpressionTypeException(mapType.KeyType(), indexExpr.Type()).Error())
	}
	return referenceexpr.NewBracketIndexExpression(baseExpr, indexExpr, mapType.ValueType()), nil
}

func validateMapType(typ typepkg.Type, ctx antlr4.ParserRuleContext) (typepkg.MapType, error) {
	if typ.Name() == typepkg.ANY_TYPE.Name() {
		return typepkg.MapOf(typepkg.ANY_TYPE, typepkg.ANY_TYPE), nil
	}
	mapType, ok := typ.(typepkg.MapType)
	if !ok {
		return typepkg.MapType{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, fmt.Sprintf("type mismatch: cannot apply indexing to type %s. expected map", pmltype.ToPMLString(typ)))
	}
	return mapType, nil
}

func removeQuotes(lit *pmlantlr.StringLitContext) string {
	text := lit.GetText()
	if len(text) < 2 {
		return text
	}
	return text[1 : len(text)-1]
}

type expressionWrapper struct {
	wrapped      expression.Expression
	expectedType typepkg.Type
}

func (e expressionWrapper) Type() typepkg.Type { return e.expectedType }

func (e expressionWrapper) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	value, err := e.wrapped.Execute(ctx, pap)
	if err != nil {
		return nil, err
	}
	return e.expectedType.Cast(value)
}

func (e expressionWrapper) ToFormattedString(indentLevel int) string {
	return e.wrapped.ToFormattedString(indentLevel)
}

func (e expressionWrapper) String() string {
	return e.wrapped.String()
}

func (e expressionWrapper) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}

func keys(m map[string]struct{}) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

type syntaxErrorCollector struct {
	*antlr4.DefaultErrorListener
	errors []compilererror.CompileError
}

func (h *syntaxErrorCollector) Errors() []compilererror.CompileError {
	return append([]compilererror.CompileError{}, h.errors...)
}

func (h *syntaxErrorCollector) SyntaxError(_ antlr4.Recognizer, _ any, line, charPositionInLine int, msg string, _ antlr4.RecognitionException) {
	h.errors = append(h.errors, compilererror.NewCompileError(compiler.NewPosition(line, charPositionInLine, 0), msg))
}

// Code generated from PMLParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package antlr // PMLParser
import "github.com/antlr4-go/antlr/v4"

type BasePMLParserVisitor struct {
	*antlr.BaseParseTreeVisitor
}

func (v *BasePMLParserVisitor) VisitPml(ctx *PmlContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitStatement(ctx *StatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitBasicStatement(ctx *BasicStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitAdminOperationStatement(ctx *AdminOperationStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitStatementBlock(ctx *StatementBlockContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitCreatePolicyStatement(ctx *CreatePolicyStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitCreateNonPCStatement(ctx *CreateNonPCStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitNonPCNodeType(ctx *NonPCNodeTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitCreateObligationStatement(ctx *CreateObligationStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitEventPattern(ctx *EventPatternContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitAnyUserPattern(ctx *AnyUserPatternContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitUserPattern(ctx *UserPatternContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitInSubject(ctx *InSubjectContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitParenSubjectPatternExpression(ctx *ParenSubjectPatternExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitNegateSubjectPatternExpression(ctx *NegateSubjectPatternExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitUsernameSubject(ctx *UsernameSubjectContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitLogicalSubjectPatternExpression(ctx *LogicalSubjectPatternExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitProcessSubject(ctx *ProcessSubjectContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitAnyOperation(ctx *AnyOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOperationPatternFunc(ctx *OperationPatternFuncContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOnPattern(ctx *OnPatternContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOnPatternBlock(ctx *OnPatternBlockContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitArgNames(ctx *ArgNamesContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitResponse(ctx *ResponseContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitResponseBlock(ctx *ResponseBlockContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitCreateProhibitionStatement(ctx *CreateProhibitionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitSetNodePropertiesStatement(ctx *SetNodePropertiesStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitAssignStatement(ctx *AssignStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitDeassignStatement(ctx *DeassignStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitAssociateStatement(ctx *AssociateStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitDissociateStatement(ctx *DissociateStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitSetResourceAccessRightsStatement(ctx *SetResourceAccessRightsStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitDeleteStatement(ctx *DeleteStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitDeleteNode(ctx *DeleteNodeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitDeleteObligation(ctx *DeleteObligationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitDeleteProhibition(ctx *DeleteProhibitionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitDeleteOperation(ctx *DeleteOperationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitVarDeclaration(ctx *VarDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitShortDeclaration(ctx *ShortDeclarationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitVarSpec(ctx *VarSpecContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitVariableAssignmentStatement(ctx *VariableAssignmentStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitAdminOpDefinitionStatement(ctx *AdminOpDefinitionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitQueryOpDefinitionStatement(ctx *QueryOpDefinitionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitResourceOpDefinitionStatement(ctx *ResourceOpDefinitionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitRoutineDefinitionStatement(ctx *RoutineDefinitionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitFunctionDefinitionStatement(ctx *FunctionDefinitionStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitAdminOpSignature(ctx *AdminOpSignatureContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitQueryOpSignature(ctx *QueryOpSignatureContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitResourceOpSignature(ctx *ResourceOpSignatureContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitRoutineSignature(ctx *RoutineSignatureContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitFunctionSignature(ctx *FunctionSignatureContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitEventCtxAnnotation(ctx *EventCtxAnnotationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitReqCapAnnotation(ctx *ReqCapAnnotationContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitEventCtxArgs(ctx *EventCtxArgsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitEventCtxArg(ctx *EventCtxArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitReqCap(ctx *ReqCapContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOperationFormalParamList(ctx *OperationFormalParamListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOperationFormalParam(ctx *OperationFormalParamContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitFormalParamList(ctx *FormalParamListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitFormalParam(ctx *FormalParamContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitReturnStatement(ctx *ReturnStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitRequireStatement(ctx *RequireStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitBasicStatementBlock(ctx *BasicStatementBlockContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitIdArr(ctx *IdArrContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOperationInvokeStatement(ctx *OperationInvokeStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitForeachStatement(ctx *ForeachStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitBreakStatement(ctx *BreakStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitContinueStatement(ctx *ContinueStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitIfStatement(ctx *IfStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitElseIfStatement(ctx *ElseIfStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitElseStatement(ctx *ElseStatementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitStringType(ctx *StringTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitBooleanType(ctx *BooleanTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitInt64Type(ctx *Int64TypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitArrayVarType(ctx *ArrayVarTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitMapVarType(ctx *MapVarTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitAnyType(ctx *AnyTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitMapType(ctx *MapTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitArrayType(ctx *ArrayTypeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitNegateExpression(ctx *NegateExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitPlusExpression(ctx *PlusExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOperationInvokeExpression(ctx *OperationInvokeExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitVariableReferenceExpression(ctx *VariableReferenceExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitLiteralExpression(ctx *LiteralExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitParenExpression(ctx *ParenExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitIndexExpression(ctx *IndexExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitEqualsExpression(ctx *EqualsExpressionContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitExpressionList(ctx *ExpressionListContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitStringLiteral(ctx *StringLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitInt64Literal(ctx *Int64LiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitBoolLiteral(ctx *BoolLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitArrayLiteral(ctx *ArrayLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitMapLiteral(ctx *MapLiteralContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitInt64Lit(ctx *Int64LitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitStringLit(ctx *StringLitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitBoolLit(ctx *BoolLitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitArrayLit(ctx *ArrayLitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitStringArrayLit(ctx *StringArrayLitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitMapLit(ctx *MapLitContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitElement(ctx *ElementContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitVariableReference(ctx *VariableReferenceContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitBracketIndex(ctx *BracketIndexContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitDotIndex(ctx *DotIndexContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOperationInvoke(ctx *OperationInvokeContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOperationInvokeArgs(ctx *OperationInvokeArgsContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitOperationInvokeArg(ctx *OperationInvokeArgContext) interface{} {
	return v.VisitChildren(ctx)
}

func (v *BasePMLParserVisitor) VisitIdIndex(ctx *IdIndexContext) interface{} {
	return v.VisitChildren(ctx)
}

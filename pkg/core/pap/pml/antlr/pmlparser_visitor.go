// Code generated from PMLParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package antlr // PMLParser
import "github.com/antlr4-go/antlr/v4"

// A complete Visitor for a parse tree produced by PMLParser.
type PMLParserVisitor interface {
	antlr.ParseTreeVisitor

	// Visit a parse tree produced by PMLParser#pml.
	VisitPml(ctx *PmlContext) interface{}

	// Visit a parse tree produced by PMLParser#statement.
	VisitStatement(ctx *StatementContext) interface{}

	// Visit a parse tree produced by PMLParser#basicStatement.
	VisitBasicStatement(ctx *BasicStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#adminOperationStatement.
	VisitAdminOperationStatement(ctx *AdminOperationStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#statementBlock.
	VisitStatementBlock(ctx *StatementBlockContext) interface{}

	// Visit a parse tree produced by PMLParser#createPolicyStatement.
	VisitCreatePolicyStatement(ctx *CreatePolicyStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#createNonPCStatement.
	VisitCreateNonPCStatement(ctx *CreateNonPCStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#nonPCNodeType.
	VisitNonPCNodeType(ctx *NonPCNodeTypeContext) interface{}

	// Visit a parse tree produced by PMLParser#createObligationStatement.
	VisitCreateObligationStatement(ctx *CreateObligationStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#eventPattern.
	VisitEventPattern(ctx *EventPatternContext) interface{}

	// Visit a parse tree produced by PMLParser#AnyUserPattern.
	VisitAnyUserPattern(ctx *AnyUserPatternContext) interface{}

	// Visit a parse tree produced by PMLParser#UserPattern.
	VisitUserPattern(ctx *UserPatternContext) interface{}

	// Visit a parse tree produced by PMLParser#InSubject.
	VisitInSubject(ctx *InSubjectContext) interface{}

	// Visit a parse tree produced by PMLParser#ParenSubjectPatternExpression.
	VisitParenSubjectPatternExpression(ctx *ParenSubjectPatternExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#NegateSubjectPatternExpression.
	VisitNegateSubjectPatternExpression(ctx *NegateSubjectPatternExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#UsernameSubject.
	VisitUsernameSubject(ctx *UsernameSubjectContext) interface{}

	// Visit a parse tree produced by PMLParser#LogicalSubjectPatternExpression.
	VisitLogicalSubjectPatternExpression(ctx *LogicalSubjectPatternExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#ProcessSubject.
	VisitProcessSubject(ctx *ProcessSubjectContext) interface{}

	// Visit a parse tree produced by PMLParser#AnyOperation.
	VisitAnyOperation(ctx *AnyOperationContext) interface{}

	// Visit a parse tree produced by PMLParser#OperationPatternFunc.
	VisitOperationPatternFunc(ctx *OperationPatternFuncContext) interface{}

	// Visit a parse tree produced by PMLParser#onPattern.
	VisitOnPattern(ctx *OnPatternContext) interface{}

	// Visit a parse tree produced by PMLParser#onPatternBlock.
	VisitOnPatternBlock(ctx *OnPatternBlockContext) interface{}

	// Visit a parse tree produced by PMLParser#argNames.
	VisitArgNames(ctx *ArgNamesContext) interface{}

	// Visit a parse tree produced by PMLParser#response.
	VisitResponse(ctx *ResponseContext) interface{}

	// Visit a parse tree produced by PMLParser#responseBlock.
	VisitResponseBlock(ctx *ResponseBlockContext) interface{}

	// Visit a parse tree produced by PMLParser#createProhibitionStatement.
	VisitCreateProhibitionStatement(ctx *CreateProhibitionStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#setNodePropertiesStatement.
	VisitSetNodePropertiesStatement(ctx *SetNodePropertiesStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#assignStatement.
	VisitAssignStatement(ctx *AssignStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#deassignStatement.
	VisitDeassignStatement(ctx *DeassignStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#associateStatement.
	VisitAssociateStatement(ctx *AssociateStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#dissociateStatement.
	VisitDissociateStatement(ctx *DissociateStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#setResourceAccessRightsStatement.
	VisitSetResourceAccessRightsStatement(ctx *SetResourceAccessRightsStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#deleteStatement.
	VisitDeleteStatement(ctx *DeleteStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#DeleteNode.
	VisitDeleteNode(ctx *DeleteNodeContext) interface{}

	// Visit a parse tree produced by PMLParser#DeleteObligation.
	VisitDeleteObligation(ctx *DeleteObligationContext) interface{}

	// Visit a parse tree produced by PMLParser#DeleteProhibition.
	VisitDeleteProhibition(ctx *DeleteProhibitionContext) interface{}

	// Visit a parse tree produced by PMLParser#DeleteOperation.
	VisitDeleteOperation(ctx *DeleteOperationContext) interface{}

	// Visit a parse tree produced by PMLParser#VarDeclaration.
	VisitVarDeclaration(ctx *VarDeclarationContext) interface{}

	// Visit a parse tree produced by PMLParser#ShortDeclaration.
	VisitShortDeclaration(ctx *ShortDeclarationContext) interface{}

	// Visit a parse tree produced by PMLParser#varSpec.
	VisitVarSpec(ctx *VarSpecContext) interface{}

	// Visit a parse tree produced by PMLParser#variableAssignmentStatement.
	VisitVariableAssignmentStatement(ctx *VariableAssignmentStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#adminOpDefinitionStatement.
	VisitAdminOpDefinitionStatement(ctx *AdminOpDefinitionStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#queryOpDefinitionStatement.
	VisitQueryOpDefinitionStatement(ctx *QueryOpDefinitionStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#resourceOpDefinitionStatement.
	VisitResourceOpDefinitionStatement(ctx *ResourceOpDefinitionStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#routineDefinitionStatement.
	VisitRoutineDefinitionStatement(ctx *RoutineDefinitionStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#functionDefinitionStatement.
	VisitFunctionDefinitionStatement(ctx *FunctionDefinitionStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#adminOpSignature.
	VisitAdminOpSignature(ctx *AdminOpSignatureContext) interface{}

	// Visit a parse tree produced by PMLParser#queryOpSignature.
	VisitQueryOpSignature(ctx *QueryOpSignatureContext) interface{}

	// Visit a parse tree produced by PMLParser#resourceOpSignature.
	VisitResourceOpSignature(ctx *ResourceOpSignatureContext) interface{}

	// Visit a parse tree produced by PMLParser#routineSignature.
	VisitRoutineSignature(ctx *RoutineSignatureContext) interface{}

	// Visit a parse tree produced by PMLParser#functionSignature.
	VisitFunctionSignature(ctx *FunctionSignatureContext) interface{}

	// Visit a parse tree produced by PMLParser#EventCtxAnnotation.
	VisitEventCtxAnnotation(ctx *EventCtxAnnotationContext) interface{}

	// Visit a parse tree produced by PMLParser#ReqCapAnnotation.
	VisitReqCapAnnotation(ctx *ReqCapAnnotationContext) interface{}

	// Visit a parse tree produced by PMLParser#eventCtxArgs.
	VisitEventCtxArgs(ctx *EventCtxArgsContext) interface{}

	// Visit a parse tree produced by PMLParser#eventCtxArg.
	VisitEventCtxArg(ctx *EventCtxArgContext) interface{}

	// Visit a parse tree produced by PMLParser#reqCap.
	VisitReqCap(ctx *ReqCapContext) interface{}

	// Visit a parse tree produced by PMLParser#operationFormalParamList.
	VisitOperationFormalParamList(ctx *OperationFormalParamListContext) interface{}

	// Visit a parse tree produced by PMLParser#operationFormalParam.
	VisitOperationFormalParam(ctx *OperationFormalParamContext) interface{}

	// Visit a parse tree produced by PMLParser#formalParamList.
	VisitFormalParamList(ctx *FormalParamListContext) interface{}

	// Visit a parse tree produced by PMLParser#formalParam.
	VisitFormalParam(ctx *FormalParamContext) interface{}

	// Visit a parse tree produced by PMLParser#returnStatement.
	VisitReturnStatement(ctx *ReturnStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#requireStatement.
	VisitRequireStatement(ctx *RequireStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#basicStatementBlock.
	VisitBasicStatementBlock(ctx *BasicStatementBlockContext) interface{}

	// Visit a parse tree produced by PMLParser#idArr.
	VisitIdArr(ctx *IdArrContext) interface{}

	// Visit a parse tree produced by PMLParser#operationInvokeStatement.
	VisitOperationInvokeStatement(ctx *OperationInvokeStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#foreachStatement.
	VisitForeachStatement(ctx *ForeachStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#breakStatement.
	VisitBreakStatement(ctx *BreakStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#continueStatement.
	VisitContinueStatement(ctx *ContinueStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#ifStatement.
	VisitIfStatement(ctx *IfStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#elseIfStatement.
	VisitElseIfStatement(ctx *ElseIfStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#elseStatement.
	VisitElseStatement(ctx *ElseStatementContext) interface{}

	// Visit a parse tree produced by PMLParser#StringType.
	VisitStringType(ctx *StringTypeContext) interface{}

	// Visit a parse tree produced by PMLParser#BooleanType.
	VisitBooleanType(ctx *BooleanTypeContext) interface{}

	// Visit a parse tree produced by PMLParser#Int64Type.
	VisitInt64Type(ctx *Int64TypeContext) interface{}

	// Visit a parse tree produced by PMLParser#ArrayVarType.
	VisitArrayVarType(ctx *ArrayVarTypeContext) interface{}

	// Visit a parse tree produced by PMLParser#MapVarType.
	VisitMapVarType(ctx *MapVarTypeContext) interface{}

	// Visit a parse tree produced by PMLParser#AnyType.
	VisitAnyType(ctx *AnyTypeContext) interface{}

	// Visit a parse tree produced by PMLParser#mapType.
	VisitMapType(ctx *MapTypeContext) interface{}

	// Visit a parse tree produced by PMLParser#arrayType.
	VisitArrayType(ctx *ArrayTypeContext) interface{}

	// Visit a parse tree produced by PMLParser#NegateExpression.
	VisitNegateExpression(ctx *NegateExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#PlusExpression.
	VisitPlusExpression(ctx *PlusExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#LogicalAndExpression.
	VisitLogicalAndExpression(ctx *LogicalAndExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#OperationInvokeExpression.
	VisitOperationInvokeExpression(ctx *OperationInvokeExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#VariableReferenceExpression.
	VisitVariableReferenceExpression(ctx *VariableReferenceExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#LiteralExpression.
	VisitLiteralExpression(ctx *LiteralExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#LogicalOrExpression.
	VisitLogicalOrExpression(ctx *LogicalOrExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#ParenExpression.
	VisitParenExpression(ctx *ParenExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#IndexExpression.
	VisitIndexExpression(ctx *IndexExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#EqualsExpression.
	VisitEqualsExpression(ctx *EqualsExpressionContext) interface{}

	// Visit a parse tree produced by PMLParser#expressionList.
	VisitExpressionList(ctx *ExpressionListContext) interface{}

	// Visit a parse tree produced by PMLParser#StringLiteral.
	VisitStringLiteral(ctx *StringLiteralContext) interface{}

	// Visit a parse tree produced by PMLParser#Int64Literal.
	VisitInt64Literal(ctx *Int64LiteralContext) interface{}

	// Visit a parse tree produced by PMLParser#BoolLiteral.
	VisitBoolLiteral(ctx *BoolLiteralContext) interface{}

	// Visit a parse tree produced by PMLParser#ArrayLiteral.
	VisitArrayLiteral(ctx *ArrayLiteralContext) interface{}

	// Visit a parse tree produced by PMLParser#MapLiteral.
	VisitMapLiteral(ctx *MapLiteralContext) interface{}

	// Visit a parse tree produced by PMLParser#int64Lit.
	VisitInt64Lit(ctx *Int64LitContext) interface{}

	// Visit a parse tree produced by PMLParser#stringLit.
	VisitStringLit(ctx *StringLitContext) interface{}

	// Visit a parse tree produced by PMLParser#boolLit.
	VisitBoolLit(ctx *BoolLitContext) interface{}

	// Visit a parse tree produced by PMLParser#arrayLit.
	VisitArrayLit(ctx *ArrayLitContext) interface{}

	// Visit a parse tree produced by PMLParser#stringArrayLit.
	VisitStringArrayLit(ctx *StringArrayLitContext) interface{}

	// Visit a parse tree produced by PMLParser#mapLit.
	VisitMapLit(ctx *MapLitContext) interface{}

	// Visit a parse tree produced by PMLParser#element.
	VisitElement(ctx *ElementContext) interface{}

	// Visit a parse tree produced by PMLParser#variableReference.
	VisitVariableReference(ctx *VariableReferenceContext) interface{}

	// Visit a parse tree produced by PMLParser#BracketIndex.
	VisitBracketIndex(ctx *BracketIndexContext) interface{}

	// Visit a parse tree produced by PMLParser#DotIndex.
	VisitDotIndex(ctx *DotIndexContext) interface{}

	// Visit a parse tree produced by PMLParser#operationInvoke.
	VisitOperationInvoke(ctx *OperationInvokeContext) interface{}

	// Visit a parse tree produced by PMLParser#operationInvokeArgs.
	VisitOperationInvokeArgs(ctx *OperationInvokeArgsContext) interface{}

	// Visit a parse tree produced by PMLParser#operationInvokeArg.
	VisitOperationInvokeArg(ctx *OperationInvokeArgContext) interface{}

	// Visit a parse tree produced by PMLParser#idIndex.
	VisitIdIndex(ctx *IdIndexContext) interface{}
}

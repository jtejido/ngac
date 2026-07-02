// Code generated from PMLParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package antlr // PMLParser
import "github.com/antlr4-go/antlr/v4"

// PMLParserListener is a complete listener for a parse tree produced by PMLParser.
type PMLParserListener interface {
	antlr.ParseTreeListener

	// EnterPml is called when entering the pml production.
	EnterPml(c *PmlContext)

	// EnterStatement is called when entering the statement production.
	EnterStatement(c *StatementContext)

	// EnterBasicStatement is called when entering the basicStatement production.
	EnterBasicStatement(c *BasicStatementContext)

	// EnterAdminOperationStatement is called when entering the adminOperationStatement production.
	EnterAdminOperationStatement(c *AdminOperationStatementContext)

	// EnterStatementBlock is called when entering the statementBlock production.
	EnterStatementBlock(c *StatementBlockContext)

	// EnterCreatePolicyStatement is called when entering the createPolicyStatement production.
	EnterCreatePolicyStatement(c *CreatePolicyStatementContext)

	// EnterCreateNonPCStatement is called when entering the createNonPCStatement production.
	EnterCreateNonPCStatement(c *CreateNonPCStatementContext)

	// EnterNonPCNodeType is called when entering the nonPCNodeType production.
	EnterNonPCNodeType(c *NonPCNodeTypeContext)

	// EnterCreateObligationStatement is called when entering the createObligationStatement production.
	EnterCreateObligationStatement(c *CreateObligationStatementContext)

	// EnterEventPattern is called when entering the eventPattern production.
	EnterEventPattern(c *EventPatternContext)

	// EnterAnyUserPattern is called when entering the AnyUserPattern production.
	EnterAnyUserPattern(c *AnyUserPatternContext)

	// EnterUserPattern is called when entering the UserPattern production.
	EnterUserPattern(c *UserPatternContext)

	// EnterInSubject is called when entering the InSubject production.
	EnterInSubject(c *InSubjectContext)

	// EnterParenSubjectPatternExpression is called when entering the ParenSubjectPatternExpression production.
	EnterParenSubjectPatternExpression(c *ParenSubjectPatternExpressionContext)

	// EnterNegateSubjectPatternExpression is called when entering the NegateSubjectPatternExpression production.
	EnterNegateSubjectPatternExpression(c *NegateSubjectPatternExpressionContext)

	// EnterUsernameSubject is called when entering the UsernameSubject production.
	EnterUsernameSubject(c *UsernameSubjectContext)

	// EnterLogicalSubjectPatternExpression is called when entering the LogicalSubjectPatternExpression production.
	EnterLogicalSubjectPatternExpression(c *LogicalSubjectPatternExpressionContext)

	// EnterProcessSubject is called when entering the ProcessSubject production.
	EnterProcessSubject(c *ProcessSubjectContext)

	// EnterAnyOperation is called when entering the AnyOperation production.
	EnterAnyOperation(c *AnyOperationContext)

	// EnterOperationPatternFunc is called when entering the OperationPatternFunc production.
	EnterOperationPatternFunc(c *OperationPatternFuncContext)

	// EnterOnPattern is called when entering the onPattern production.
	EnterOnPattern(c *OnPatternContext)

	// EnterOnPatternBlock is called when entering the onPatternBlock production.
	EnterOnPatternBlock(c *OnPatternBlockContext)

	// EnterArgNames is called when entering the argNames production.
	EnterArgNames(c *ArgNamesContext)

	// EnterResponse is called when entering the response production.
	EnterResponse(c *ResponseContext)

	// EnterResponseBlock is called when entering the responseBlock production.
	EnterResponseBlock(c *ResponseBlockContext)

	// EnterCreateProhibitionStatement is called when entering the createProhibitionStatement production.
	EnterCreateProhibitionStatement(c *CreateProhibitionStatementContext)

	// EnterSetNodePropertiesStatement is called when entering the setNodePropertiesStatement production.
	EnterSetNodePropertiesStatement(c *SetNodePropertiesStatementContext)

	// EnterAssignStatement is called when entering the assignStatement production.
	EnterAssignStatement(c *AssignStatementContext)

	// EnterDeassignStatement is called when entering the deassignStatement production.
	EnterDeassignStatement(c *DeassignStatementContext)

	// EnterAssociateStatement is called when entering the associateStatement production.
	EnterAssociateStatement(c *AssociateStatementContext)

	// EnterDissociateStatement is called when entering the dissociateStatement production.
	EnterDissociateStatement(c *DissociateStatementContext)

	// EnterSetResourceAccessRightsStatement is called when entering the setResourceAccessRightsStatement production.
	EnterSetResourceAccessRightsStatement(c *SetResourceAccessRightsStatementContext)

	// EnterDeleteStatement is called when entering the deleteStatement production.
	EnterDeleteStatement(c *DeleteStatementContext)

	// EnterDeleteNode is called when entering the DeleteNode production.
	EnterDeleteNode(c *DeleteNodeContext)

	// EnterDeleteObligation is called when entering the DeleteObligation production.
	EnterDeleteObligation(c *DeleteObligationContext)

	// EnterDeleteProhibition is called when entering the DeleteProhibition production.
	EnterDeleteProhibition(c *DeleteProhibitionContext)

	// EnterDeleteOperation is called when entering the DeleteOperation production.
	EnterDeleteOperation(c *DeleteOperationContext)

	// EnterVarDeclaration is called when entering the VarDeclaration production.
	EnterVarDeclaration(c *VarDeclarationContext)

	// EnterShortDeclaration is called when entering the ShortDeclaration production.
	EnterShortDeclaration(c *ShortDeclarationContext)

	// EnterVarSpec is called when entering the varSpec production.
	EnterVarSpec(c *VarSpecContext)

	// EnterVariableAssignmentStatement is called when entering the variableAssignmentStatement production.
	EnterVariableAssignmentStatement(c *VariableAssignmentStatementContext)

	// EnterAdminOpDefinitionStatement is called when entering the adminOpDefinitionStatement production.
	EnterAdminOpDefinitionStatement(c *AdminOpDefinitionStatementContext)

	// EnterQueryOpDefinitionStatement is called when entering the queryOpDefinitionStatement production.
	EnterQueryOpDefinitionStatement(c *QueryOpDefinitionStatementContext)

	// EnterResourceOpDefinitionStatement is called when entering the resourceOpDefinitionStatement production.
	EnterResourceOpDefinitionStatement(c *ResourceOpDefinitionStatementContext)

	// EnterRoutineDefinitionStatement is called when entering the routineDefinitionStatement production.
	EnterRoutineDefinitionStatement(c *RoutineDefinitionStatementContext)

	// EnterFunctionDefinitionStatement is called when entering the functionDefinitionStatement production.
	EnterFunctionDefinitionStatement(c *FunctionDefinitionStatementContext)

	// EnterAdminOpSignature is called when entering the adminOpSignature production.
	EnterAdminOpSignature(c *AdminOpSignatureContext)

	// EnterQueryOpSignature is called when entering the queryOpSignature production.
	EnterQueryOpSignature(c *QueryOpSignatureContext)

	// EnterResourceOpSignature is called when entering the resourceOpSignature production.
	EnterResourceOpSignature(c *ResourceOpSignatureContext)

	// EnterRoutineSignature is called when entering the routineSignature production.
	EnterRoutineSignature(c *RoutineSignatureContext)

	// EnterFunctionSignature is called when entering the functionSignature production.
	EnterFunctionSignature(c *FunctionSignatureContext)

	// EnterEventCtxAnnotation is called when entering the EventCtxAnnotation production.
	EnterEventCtxAnnotation(c *EventCtxAnnotationContext)

	// EnterReqCapAnnotation is called when entering the ReqCapAnnotation production.
	EnterReqCapAnnotation(c *ReqCapAnnotationContext)

	// EnterEventCtxArgs is called when entering the eventCtxArgs production.
	EnterEventCtxArgs(c *EventCtxArgsContext)

	// EnterEventCtxArg is called when entering the eventCtxArg production.
	EnterEventCtxArg(c *EventCtxArgContext)

	// EnterReqCap is called when entering the reqCap production.
	EnterReqCap(c *ReqCapContext)

	// EnterOperationFormalParamList is called when entering the operationFormalParamList production.
	EnterOperationFormalParamList(c *OperationFormalParamListContext)

	// EnterOperationFormalParam is called when entering the operationFormalParam production.
	EnterOperationFormalParam(c *OperationFormalParamContext)

	// EnterFormalParamList is called when entering the formalParamList production.
	EnterFormalParamList(c *FormalParamListContext)

	// EnterFormalParam is called when entering the formalParam production.
	EnterFormalParam(c *FormalParamContext)

	// EnterReturnStatement is called when entering the returnStatement production.
	EnterReturnStatement(c *ReturnStatementContext)

	// EnterRequireStatement is called when entering the requireStatement production.
	EnterRequireStatement(c *RequireStatementContext)

	// EnterBasicStatementBlock is called when entering the basicStatementBlock production.
	EnterBasicStatementBlock(c *BasicStatementBlockContext)

	// EnterIdArr is called when entering the idArr production.
	EnterIdArr(c *IdArrContext)

	// EnterOperationInvokeStatement is called when entering the operationInvokeStatement production.
	EnterOperationInvokeStatement(c *OperationInvokeStatementContext)

	// EnterForeachStatement is called when entering the foreachStatement production.
	EnterForeachStatement(c *ForeachStatementContext)

	// EnterBreakStatement is called when entering the breakStatement production.
	EnterBreakStatement(c *BreakStatementContext)

	// EnterContinueStatement is called when entering the continueStatement production.
	EnterContinueStatement(c *ContinueStatementContext)

	// EnterIfStatement is called when entering the ifStatement production.
	EnterIfStatement(c *IfStatementContext)

	// EnterElseIfStatement is called when entering the elseIfStatement production.
	EnterElseIfStatement(c *ElseIfStatementContext)

	// EnterElseStatement is called when entering the elseStatement production.
	EnterElseStatement(c *ElseStatementContext)

	// EnterStringType is called when entering the StringType production.
	EnterStringType(c *StringTypeContext)

	// EnterBooleanType is called when entering the BooleanType production.
	EnterBooleanType(c *BooleanTypeContext)

	// EnterInt64Type is called when entering the Int64Type production.
	EnterInt64Type(c *Int64TypeContext)

	// EnterArrayVarType is called when entering the ArrayVarType production.
	EnterArrayVarType(c *ArrayVarTypeContext)

	// EnterMapVarType is called when entering the MapVarType production.
	EnterMapVarType(c *MapVarTypeContext)

	// EnterAnyType is called when entering the AnyType production.
	EnterAnyType(c *AnyTypeContext)

	// EnterMapType is called when entering the mapType production.
	EnterMapType(c *MapTypeContext)

	// EnterArrayType is called when entering the arrayType production.
	EnterArrayType(c *ArrayTypeContext)

	// EnterNegateExpression is called when entering the NegateExpression production.
	EnterNegateExpression(c *NegateExpressionContext)

	// EnterPlusExpression is called when entering the PlusExpression production.
	EnterPlusExpression(c *PlusExpressionContext)

	// EnterLogicalAndExpression is called when entering the LogicalAndExpression production.
	EnterLogicalAndExpression(c *LogicalAndExpressionContext)

	// EnterOperationInvokeExpression is called when entering the OperationInvokeExpression production.
	EnterOperationInvokeExpression(c *OperationInvokeExpressionContext)

	// EnterVariableReferenceExpression is called when entering the VariableReferenceExpression production.
	EnterVariableReferenceExpression(c *VariableReferenceExpressionContext)

	// EnterLiteralExpression is called when entering the LiteralExpression production.
	EnterLiteralExpression(c *LiteralExpressionContext)

	// EnterLogicalOrExpression is called when entering the LogicalOrExpression production.
	EnterLogicalOrExpression(c *LogicalOrExpressionContext)

	// EnterParenExpression is called when entering the ParenExpression production.
	EnterParenExpression(c *ParenExpressionContext)

	// EnterIndexExpression is called when entering the IndexExpression production.
	EnterIndexExpression(c *IndexExpressionContext)

	// EnterEqualsExpression is called when entering the EqualsExpression production.
	EnterEqualsExpression(c *EqualsExpressionContext)

	// EnterExpressionList is called when entering the expressionList production.
	EnterExpressionList(c *ExpressionListContext)

	// EnterStringLiteral is called when entering the StringLiteral production.
	EnterStringLiteral(c *StringLiteralContext)

	// EnterInt64Literal is called when entering the Int64Literal production.
	EnterInt64Literal(c *Int64LiteralContext)

	// EnterBoolLiteral is called when entering the BoolLiteral production.
	EnterBoolLiteral(c *BoolLiteralContext)

	// EnterArrayLiteral is called when entering the ArrayLiteral production.
	EnterArrayLiteral(c *ArrayLiteralContext)

	// EnterMapLiteral is called when entering the MapLiteral production.
	EnterMapLiteral(c *MapLiteralContext)

	// EnterInt64Lit is called when entering the int64Lit production.
	EnterInt64Lit(c *Int64LitContext)

	// EnterStringLit is called when entering the stringLit production.
	EnterStringLit(c *StringLitContext)

	// EnterBoolLit is called when entering the boolLit production.
	EnterBoolLit(c *BoolLitContext)

	// EnterArrayLit is called when entering the arrayLit production.
	EnterArrayLit(c *ArrayLitContext)

	// EnterStringArrayLit is called when entering the stringArrayLit production.
	EnterStringArrayLit(c *StringArrayLitContext)

	// EnterMapLit is called when entering the mapLit production.
	EnterMapLit(c *MapLitContext)

	// EnterElement is called when entering the element production.
	EnterElement(c *ElementContext)

	// EnterVariableReference is called when entering the variableReference production.
	EnterVariableReference(c *VariableReferenceContext)

	// EnterBracketIndex is called when entering the BracketIndex production.
	EnterBracketIndex(c *BracketIndexContext)

	// EnterDotIndex is called when entering the DotIndex production.
	EnterDotIndex(c *DotIndexContext)

	// EnterOperationInvoke is called when entering the operationInvoke production.
	EnterOperationInvoke(c *OperationInvokeContext)

	// EnterOperationInvokeArgs is called when entering the operationInvokeArgs production.
	EnterOperationInvokeArgs(c *OperationInvokeArgsContext)

	// EnterOperationInvokeArg is called when entering the operationInvokeArg production.
	EnterOperationInvokeArg(c *OperationInvokeArgContext)

	// EnterIdIndex is called when entering the idIndex production.
	EnterIdIndex(c *IdIndexContext)

	// ExitPml is called when exiting the pml production.
	ExitPml(c *PmlContext)

	// ExitStatement is called when exiting the statement production.
	ExitStatement(c *StatementContext)

	// ExitBasicStatement is called when exiting the basicStatement production.
	ExitBasicStatement(c *BasicStatementContext)

	// ExitAdminOperationStatement is called when exiting the adminOperationStatement production.
	ExitAdminOperationStatement(c *AdminOperationStatementContext)

	// ExitStatementBlock is called when exiting the statementBlock production.
	ExitStatementBlock(c *StatementBlockContext)

	// ExitCreatePolicyStatement is called when exiting the createPolicyStatement production.
	ExitCreatePolicyStatement(c *CreatePolicyStatementContext)

	// ExitCreateNonPCStatement is called when exiting the createNonPCStatement production.
	ExitCreateNonPCStatement(c *CreateNonPCStatementContext)

	// ExitNonPCNodeType is called when exiting the nonPCNodeType production.
	ExitNonPCNodeType(c *NonPCNodeTypeContext)

	// ExitCreateObligationStatement is called when exiting the createObligationStatement production.
	ExitCreateObligationStatement(c *CreateObligationStatementContext)

	// ExitEventPattern is called when exiting the eventPattern production.
	ExitEventPattern(c *EventPatternContext)

	// ExitAnyUserPattern is called when exiting the AnyUserPattern production.
	ExitAnyUserPattern(c *AnyUserPatternContext)

	// ExitUserPattern is called when exiting the UserPattern production.
	ExitUserPattern(c *UserPatternContext)

	// ExitInSubject is called when exiting the InSubject production.
	ExitInSubject(c *InSubjectContext)

	// ExitParenSubjectPatternExpression is called when exiting the ParenSubjectPatternExpression production.
	ExitParenSubjectPatternExpression(c *ParenSubjectPatternExpressionContext)

	// ExitNegateSubjectPatternExpression is called when exiting the NegateSubjectPatternExpression production.
	ExitNegateSubjectPatternExpression(c *NegateSubjectPatternExpressionContext)

	// ExitUsernameSubject is called when exiting the UsernameSubject production.
	ExitUsernameSubject(c *UsernameSubjectContext)

	// ExitLogicalSubjectPatternExpression is called when exiting the LogicalSubjectPatternExpression production.
	ExitLogicalSubjectPatternExpression(c *LogicalSubjectPatternExpressionContext)

	// ExitProcessSubject is called when exiting the ProcessSubject production.
	ExitProcessSubject(c *ProcessSubjectContext)

	// ExitAnyOperation is called when exiting the AnyOperation production.
	ExitAnyOperation(c *AnyOperationContext)

	// ExitOperationPatternFunc is called when exiting the OperationPatternFunc production.
	ExitOperationPatternFunc(c *OperationPatternFuncContext)

	// ExitOnPattern is called when exiting the onPattern production.
	ExitOnPattern(c *OnPatternContext)

	// ExitOnPatternBlock is called when exiting the onPatternBlock production.
	ExitOnPatternBlock(c *OnPatternBlockContext)

	// ExitArgNames is called when exiting the argNames production.
	ExitArgNames(c *ArgNamesContext)

	// ExitResponse is called when exiting the response production.
	ExitResponse(c *ResponseContext)

	// ExitResponseBlock is called when exiting the responseBlock production.
	ExitResponseBlock(c *ResponseBlockContext)

	// ExitCreateProhibitionStatement is called when exiting the createProhibitionStatement production.
	ExitCreateProhibitionStatement(c *CreateProhibitionStatementContext)

	// ExitSetNodePropertiesStatement is called when exiting the setNodePropertiesStatement production.
	ExitSetNodePropertiesStatement(c *SetNodePropertiesStatementContext)

	// ExitAssignStatement is called when exiting the assignStatement production.
	ExitAssignStatement(c *AssignStatementContext)

	// ExitDeassignStatement is called when exiting the deassignStatement production.
	ExitDeassignStatement(c *DeassignStatementContext)

	// ExitAssociateStatement is called when exiting the associateStatement production.
	ExitAssociateStatement(c *AssociateStatementContext)

	// ExitDissociateStatement is called when exiting the dissociateStatement production.
	ExitDissociateStatement(c *DissociateStatementContext)

	// ExitSetResourceAccessRightsStatement is called when exiting the setResourceAccessRightsStatement production.
	ExitSetResourceAccessRightsStatement(c *SetResourceAccessRightsStatementContext)

	// ExitDeleteStatement is called when exiting the deleteStatement production.
	ExitDeleteStatement(c *DeleteStatementContext)

	// ExitDeleteNode is called when exiting the DeleteNode production.
	ExitDeleteNode(c *DeleteNodeContext)

	// ExitDeleteObligation is called when exiting the DeleteObligation production.
	ExitDeleteObligation(c *DeleteObligationContext)

	// ExitDeleteProhibition is called when exiting the DeleteProhibition production.
	ExitDeleteProhibition(c *DeleteProhibitionContext)

	// ExitDeleteOperation is called when exiting the DeleteOperation production.
	ExitDeleteOperation(c *DeleteOperationContext)

	// ExitVarDeclaration is called when exiting the VarDeclaration production.
	ExitVarDeclaration(c *VarDeclarationContext)

	// ExitShortDeclaration is called when exiting the ShortDeclaration production.
	ExitShortDeclaration(c *ShortDeclarationContext)

	// ExitVarSpec is called when exiting the varSpec production.
	ExitVarSpec(c *VarSpecContext)

	// ExitVariableAssignmentStatement is called when exiting the variableAssignmentStatement production.
	ExitVariableAssignmentStatement(c *VariableAssignmentStatementContext)

	// ExitAdminOpDefinitionStatement is called when exiting the adminOpDefinitionStatement production.
	ExitAdminOpDefinitionStatement(c *AdminOpDefinitionStatementContext)

	// ExitQueryOpDefinitionStatement is called when exiting the queryOpDefinitionStatement production.
	ExitQueryOpDefinitionStatement(c *QueryOpDefinitionStatementContext)

	// ExitResourceOpDefinitionStatement is called when exiting the resourceOpDefinitionStatement production.
	ExitResourceOpDefinitionStatement(c *ResourceOpDefinitionStatementContext)

	// ExitRoutineDefinitionStatement is called when exiting the routineDefinitionStatement production.
	ExitRoutineDefinitionStatement(c *RoutineDefinitionStatementContext)

	// ExitFunctionDefinitionStatement is called when exiting the functionDefinitionStatement production.
	ExitFunctionDefinitionStatement(c *FunctionDefinitionStatementContext)

	// ExitAdminOpSignature is called when exiting the adminOpSignature production.
	ExitAdminOpSignature(c *AdminOpSignatureContext)

	// ExitQueryOpSignature is called when exiting the queryOpSignature production.
	ExitQueryOpSignature(c *QueryOpSignatureContext)

	// ExitResourceOpSignature is called when exiting the resourceOpSignature production.
	ExitResourceOpSignature(c *ResourceOpSignatureContext)

	// ExitRoutineSignature is called when exiting the routineSignature production.
	ExitRoutineSignature(c *RoutineSignatureContext)

	// ExitFunctionSignature is called when exiting the functionSignature production.
	ExitFunctionSignature(c *FunctionSignatureContext)

	// ExitEventCtxAnnotation is called when exiting the EventCtxAnnotation production.
	ExitEventCtxAnnotation(c *EventCtxAnnotationContext)

	// ExitReqCapAnnotation is called when exiting the ReqCapAnnotation production.
	ExitReqCapAnnotation(c *ReqCapAnnotationContext)

	// ExitEventCtxArgs is called when exiting the eventCtxArgs production.
	ExitEventCtxArgs(c *EventCtxArgsContext)

	// ExitEventCtxArg is called when exiting the eventCtxArg production.
	ExitEventCtxArg(c *EventCtxArgContext)

	// ExitReqCap is called when exiting the reqCap production.
	ExitReqCap(c *ReqCapContext)

	// ExitOperationFormalParamList is called when exiting the operationFormalParamList production.
	ExitOperationFormalParamList(c *OperationFormalParamListContext)

	// ExitOperationFormalParam is called when exiting the operationFormalParam production.
	ExitOperationFormalParam(c *OperationFormalParamContext)

	// ExitFormalParamList is called when exiting the formalParamList production.
	ExitFormalParamList(c *FormalParamListContext)

	// ExitFormalParam is called when exiting the formalParam production.
	ExitFormalParam(c *FormalParamContext)

	// ExitReturnStatement is called when exiting the returnStatement production.
	ExitReturnStatement(c *ReturnStatementContext)

	// ExitRequireStatement is called when exiting the requireStatement production.
	ExitRequireStatement(c *RequireStatementContext)

	// ExitBasicStatementBlock is called when exiting the basicStatementBlock production.
	ExitBasicStatementBlock(c *BasicStatementBlockContext)

	// ExitIdArr is called when exiting the idArr production.
	ExitIdArr(c *IdArrContext)

	// ExitOperationInvokeStatement is called when exiting the operationInvokeStatement production.
	ExitOperationInvokeStatement(c *OperationInvokeStatementContext)

	// ExitForeachStatement is called when exiting the foreachStatement production.
	ExitForeachStatement(c *ForeachStatementContext)

	// ExitBreakStatement is called when exiting the breakStatement production.
	ExitBreakStatement(c *BreakStatementContext)

	// ExitContinueStatement is called when exiting the continueStatement production.
	ExitContinueStatement(c *ContinueStatementContext)

	// ExitIfStatement is called when exiting the ifStatement production.
	ExitIfStatement(c *IfStatementContext)

	// ExitElseIfStatement is called when exiting the elseIfStatement production.
	ExitElseIfStatement(c *ElseIfStatementContext)

	// ExitElseStatement is called when exiting the elseStatement production.
	ExitElseStatement(c *ElseStatementContext)

	// ExitStringType is called when exiting the StringType production.
	ExitStringType(c *StringTypeContext)

	// ExitBooleanType is called when exiting the BooleanType production.
	ExitBooleanType(c *BooleanTypeContext)

	// ExitInt64Type is called when exiting the Int64Type production.
	ExitInt64Type(c *Int64TypeContext)

	// ExitArrayVarType is called when exiting the ArrayVarType production.
	ExitArrayVarType(c *ArrayVarTypeContext)

	// ExitMapVarType is called when exiting the MapVarType production.
	ExitMapVarType(c *MapVarTypeContext)

	// ExitAnyType is called when exiting the AnyType production.
	ExitAnyType(c *AnyTypeContext)

	// ExitMapType is called when exiting the mapType production.
	ExitMapType(c *MapTypeContext)

	// ExitArrayType is called when exiting the arrayType production.
	ExitArrayType(c *ArrayTypeContext)

	// ExitNegateExpression is called when exiting the NegateExpression production.
	ExitNegateExpression(c *NegateExpressionContext)

	// ExitPlusExpression is called when exiting the PlusExpression production.
	ExitPlusExpression(c *PlusExpressionContext)

	// ExitLogicalAndExpression is called when exiting the LogicalAndExpression production.
	ExitLogicalAndExpression(c *LogicalAndExpressionContext)

	// ExitOperationInvokeExpression is called when exiting the OperationInvokeExpression production.
	ExitOperationInvokeExpression(c *OperationInvokeExpressionContext)

	// ExitVariableReferenceExpression is called when exiting the VariableReferenceExpression production.
	ExitVariableReferenceExpression(c *VariableReferenceExpressionContext)

	// ExitLiteralExpression is called when exiting the LiteralExpression production.
	ExitLiteralExpression(c *LiteralExpressionContext)

	// ExitLogicalOrExpression is called when exiting the LogicalOrExpression production.
	ExitLogicalOrExpression(c *LogicalOrExpressionContext)

	// ExitParenExpression is called when exiting the ParenExpression production.
	ExitParenExpression(c *ParenExpressionContext)

	// ExitIndexExpression is called when exiting the IndexExpression production.
	ExitIndexExpression(c *IndexExpressionContext)

	// ExitEqualsExpression is called when exiting the EqualsExpression production.
	ExitEqualsExpression(c *EqualsExpressionContext)

	// ExitExpressionList is called when exiting the expressionList production.
	ExitExpressionList(c *ExpressionListContext)

	// ExitStringLiteral is called when exiting the StringLiteral production.
	ExitStringLiteral(c *StringLiteralContext)

	// ExitInt64Literal is called when exiting the Int64Literal production.
	ExitInt64Literal(c *Int64LiteralContext)

	// ExitBoolLiteral is called when exiting the BoolLiteral production.
	ExitBoolLiteral(c *BoolLiteralContext)

	// ExitArrayLiteral is called when exiting the ArrayLiteral production.
	ExitArrayLiteral(c *ArrayLiteralContext)

	// ExitMapLiteral is called when exiting the MapLiteral production.
	ExitMapLiteral(c *MapLiteralContext)

	// ExitInt64Lit is called when exiting the int64Lit production.
	ExitInt64Lit(c *Int64LitContext)

	// ExitStringLit is called when exiting the stringLit production.
	ExitStringLit(c *StringLitContext)

	// ExitBoolLit is called when exiting the boolLit production.
	ExitBoolLit(c *BoolLitContext)

	// ExitArrayLit is called when exiting the arrayLit production.
	ExitArrayLit(c *ArrayLitContext)

	// ExitStringArrayLit is called when exiting the stringArrayLit production.
	ExitStringArrayLit(c *StringArrayLitContext)

	// ExitMapLit is called when exiting the mapLit production.
	ExitMapLit(c *MapLitContext)

	// ExitElement is called when exiting the element production.
	ExitElement(c *ElementContext)

	// ExitVariableReference is called when exiting the variableReference production.
	ExitVariableReference(c *VariableReferenceContext)

	// ExitBracketIndex is called when exiting the BracketIndex production.
	ExitBracketIndex(c *BracketIndexContext)

	// ExitDotIndex is called when exiting the DotIndex production.
	ExitDotIndex(c *DotIndexContext)

	// ExitOperationInvoke is called when exiting the operationInvoke production.
	ExitOperationInvoke(c *OperationInvokeContext)

	// ExitOperationInvokeArgs is called when exiting the operationInvokeArgs production.
	ExitOperationInvokeArgs(c *OperationInvokeArgsContext)

	// ExitOperationInvokeArg is called when exiting the operationInvokeArg production.
	ExitOperationInvokeArg(c *OperationInvokeArgContext)

	// ExitIdIndex is called when exiting the idIndex production.
	ExitIdIndex(c *IdIndexContext)
}

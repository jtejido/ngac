// Code generated from PMLParser.g4 by ANTLR 4.13.2. DO NOT EDIT.

package antlr // PMLParser
import "github.com/antlr4-go/antlr/v4"

// BasePMLParserListener is a complete listener for a parse tree produced by PMLParser.
type BasePMLParserListener struct{}

var _ PMLParserListener = &BasePMLParserListener{}

// VisitTerminal is called when a terminal node is visited.
func (s *BasePMLParserListener) VisitTerminal(node antlr.TerminalNode) {}

// VisitErrorNode is called when an error node is visited.
func (s *BasePMLParserListener) VisitErrorNode(node antlr.ErrorNode) {}

// EnterEveryRule is called when any rule is entered.
func (s *BasePMLParserListener) EnterEveryRule(ctx antlr.ParserRuleContext) {}

// ExitEveryRule is called when any rule is exited.
func (s *BasePMLParserListener) ExitEveryRule(ctx antlr.ParserRuleContext) {}

// EnterPml is called when production pml is entered.
func (s *BasePMLParserListener) EnterPml(ctx *PmlContext) {}

// ExitPml is called when production pml is exited.
func (s *BasePMLParserListener) ExitPml(ctx *PmlContext) {}

// EnterStatement is called when production statement is entered.
func (s *BasePMLParserListener) EnterStatement(ctx *StatementContext) {}

// ExitStatement is called when production statement is exited.
func (s *BasePMLParserListener) ExitStatement(ctx *StatementContext) {}

// EnterBasicStatement is called when production basicStatement is entered.
func (s *BasePMLParserListener) EnterBasicStatement(ctx *BasicStatementContext) {}

// ExitBasicStatement is called when production basicStatement is exited.
func (s *BasePMLParserListener) ExitBasicStatement(ctx *BasicStatementContext) {}

// EnterAdminOperationStatement is called when production adminOperationStatement is entered.
func (s *BasePMLParserListener) EnterAdminOperationStatement(ctx *AdminOperationStatementContext) {}

// ExitAdminOperationStatement is called when production adminOperationStatement is exited.
func (s *BasePMLParserListener) ExitAdminOperationStatement(ctx *AdminOperationStatementContext) {}

// EnterStatementBlock is called when production statementBlock is entered.
func (s *BasePMLParserListener) EnterStatementBlock(ctx *StatementBlockContext) {}

// ExitStatementBlock is called when production statementBlock is exited.
func (s *BasePMLParserListener) ExitStatementBlock(ctx *StatementBlockContext) {}

// EnterCreatePolicyStatement is called when production createPolicyStatement is entered.
func (s *BasePMLParserListener) EnterCreatePolicyStatement(ctx *CreatePolicyStatementContext) {}

// ExitCreatePolicyStatement is called when production createPolicyStatement is exited.
func (s *BasePMLParserListener) ExitCreatePolicyStatement(ctx *CreatePolicyStatementContext) {}

// EnterCreateNonPCStatement is called when production createNonPCStatement is entered.
func (s *BasePMLParserListener) EnterCreateNonPCStatement(ctx *CreateNonPCStatementContext) {}

// ExitCreateNonPCStatement is called when production createNonPCStatement is exited.
func (s *BasePMLParserListener) ExitCreateNonPCStatement(ctx *CreateNonPCStatementContext) {}

// EnterNonPCNodeType is called when production nonPCNodeType is entered.
func (s *BasePMLParserListener) EnterNonPCNodeType(ctx *NonPCNodeTypeContext) {}

// ExitNonPCNodeType is called when production nonPCNodeType is exited.
func (s *BasePMLParserListener) ExitNonPCNodeType(ctx *NonPCNodeTypeContext) {}

// EnterCreateObligationStatement is called when production createObligationStatement is entered.
func (s *BasePMLParserListener) EnterCreateObligationStatement(ctx *CreateObligationStatementContext) {
}

// ExitCreateObligationStatement is called when production createObligationStatement is exited.
func (s *BasePMLParserListener) ExitCreateObligationStatement(ctx *CreateObligationStatementContext) {
}

// EnterEventPattern is called when production eventPattern is entered.
func (s *BasePMLParserListener) EnterEventPattern(ctx *EventPatternContext) {}

// ExitEventPattern is called when production eventPattern is exited.
func (s *BasePMLParserListener) ExitEventPattern(ctx *EventPatternContext) {}

// EnterAnyUserPattern is called when production AnyUserPattern is entered.
func (s *BasePMLParserListener) EnterAnyUserPattern(ctx *AnyUserPatternContext) {}

// ExitAnyUserPattern is called when production AnyUserPattern is exited.
func (s *BasePMLParserListener) ExitAnyUserPattern(ctx *AnyUserPatternContext) {}

// EnterUserPattern is called when production UserPattern is entered.
func (s *BasePMLParserListener) EnterUserPattern(ctx *UserPatternContext) {}

// ExitUserPattern is called when production UserPattern is exited.
func (s *BasePMLParserListener) ExitUserPattern(ctx *UserPatternContext) {}

// EnterInSubject is called when production InSubject is entered.
func (s *BasePMLParserListener) EnterInSubject(ctx *InSubjectContext) {}

// ExitInSubject is called when production InSubject is exited.
func (s *BasePMLParserListener) ExitInSubject(ctx *InSubjectContext) {}

// EnterParenSubjectPatternExpression is called when production ParenSubjectPatternExpression is entered.
func (s *BasePMLParserListener) EnterParenSubjectPatternExpression(ctx *ParenSubjectPatternExpressionContext) {
}

// ExitParenSubjectPatternExpression is called when production ParenSubjectPatternExpression is exited.
func (s *BasePMLParserListener) ExitParenSubjectPatternExpression(ctx *ParenSubjectPatternExpressionContext) {
}

// EnterNegateSubjectPatternExpression is called when production NegateSubjectPatternExpression is entered.
func (s *BasePMLParserListener) EnterNegateSubjectPatternExpression(ctx *NegateSubjectPatternExpressionContext) {
}

// ExitNegateSubjectPatternExpression is called when production NegateSubjectPatternExpression is exited.
func (s *BasePMLParserListener) ExitNegateSubjectPatternExpression(ctx *NegateSubjectPatternExpressionContext) {
}

// EnterUsernameSubject is called when production UsernameSubject is entered.
func (s *BasePMLParserListener) EnterUsernameSubject(ctx *UsernameSubjectContext) {}

// ExitUsernameSubject is called when production UsernameSubject is exited.
func (s *BasePMLParserListener) ExitUsernameSubject(ctx *UsernameSubjectContext) {}

// EnterLogicalSubjectPatternExpression is called when production LogicalSubjectPatternExpression is entered.
func (s *BasePMLParserListener) EnterLogicalSubjectPatternExpression(ctx *LogicalSubjectPatternExpressionContext) {
}

// ExitLogicalSubjectPatternExpression is called when production LogicalSubjectPatternExpression is exited.
func (s *BasePMLParserListener) ExitLogicalSubjectPatternExpression(ctx *LogicalSubjectPatternExpressionContext) {
}

// EnterProcessSubject is called when production ProcessSubject is entered.
func (s *BasePMLParserListener) EnterProcessSubject(ctx *ProcessSubjectContext) {}

// ExitProcessSubject is called when production ProcessSubject is exited.
func (s *BasePMLParserListener) ExitProcessSubject(ctx *ProcessSubjectContext) {}

// EnterAnyOperation is called when production AnyOperation is entered.
func (s *BasePMLParserListener) EnterAnyOperation(ctx *AnyOperationContext) {}

// ExitAnyOperation is called when production AnyOperation is exited.
func (s *BasePMLParserListener) ExitAnyOperation(ctx *AnyOperationContext) {}

// EnterOperationPatternFunc is called when production OperationPatternFunc is entered.
func (s *BasePMLParserListener) EnterOperationPatternFunc(ctx *OperationPatternFuncContext) {}

// ExitOperationPatternFunc is called when production OperationPatternFunc is exited.
func (s *BasePMLParserListener) ExitOperationPatternFunc(ctx *OperationPatternFuncContext) {}

// EnterOnPattern is called when production onPattern is entered.
func (s *BasePMLParserListener) EnterOnPattern(ctx *OnPatternContext) {}

// ExitOnPattern is called when production onPattern is exited.
func (s *BasePMLParserListener) ExitOnPattern(ctx *OnPatternContext) {}

// EnterOnPatternBlock is called when production onPatternBlock is entered.
func (s *BasePMLParserListener) EnterOnPatternBlock(ctx *OnPatternBlockContext) {}

// ExitOnPatternBlock is called when production onPatternBlock is exited.
func (s *BasePMLParserListener) ExitOnPatternBlock(ctx *OnPatternBlockContext) {}

// EnterArgNames is called when production argNames is entered.
func (s *BasePMLParserListener) EnterArgNames(ctx *ArgNamesContext) {}

// ExitArgNames is called when production argNames is exited.
func (s *BasePMLParserListener) ExitArgNames(ctx *ArgNamesContext) {}

// EnterResponse is called when production response is entered.
func (s *BasePMLParserListener) EnterResponse(ctx *ResponseContext) {}

// ExitResponse is called when production response is exited.
func (s *BasePMLParserListener) ExitResponse(ctx *ResponseContext) {}

// EnterResponseBlock is called when production responseBlock is entered.
func (s *BasePMLParserListener) EnterResponseBlock(ctx *ResponseBlockContext) {}

// ExitResponseBlock is called when production responseBlock is exited.
func (s *BasePMLParserListener) ExitResponseBlock(ctx *ResponseBlockContext) {}

// EnterCreateProhibitionStatement is called when production createProhibitionStatement is entered.
func (s *BasePMLParserListener) EnterCreateProhibitionStatement(ctx *CreateProhibitionStatementContext) {
}

// ExitCreateProhibitionStatement is called when production createProhibitionStatement is exited.
func (s *BasePMLParserListener) ExitCreateProhibitionStatement(ctx *CreateProhibitionStatementContext) {
}

// EnterSetNodePropertiesStatement is called when production setNodePropertiesStatement is entered.
func (s *BasePMLParserListener) EnterSetNodePropertiesStatement(ctx *SetNodePropertiesStatementContext) {
}

// ExitSetNodePropertiesStatement is called when production setNodePropertiesStatement is exited.
func (s *BasePMLParserListener) ExitSetNodePropertiesStatement(ctx *SetNodePropertiesStatementContext) {
}

// EnterAssignStatement is called when production assignStatement is entered.
func (s *BasePMLParserListener) EnterAssignStatement(ctx *AssignStatementContext) {}

// ExitAssignStatement is called when production assignStatement is exited.
func (s *BasePMLParserListener) ExitAssignStatement(ctx *AssignStatementContext) {}

// EnterDeassignStatement is called when production deassignStatement is entered.
func (s *BasePMLParserListener) EnterDeassignStatement(ctx *DeassignStatementContext) {}

// ExitDeassignStatement is called when production deassignStatement is exited.
func (s *BasePMLParserListener) ExitDeassignStatement(ctx *DeassignStatementContext) {}

// EnterAssociateStatement is called when production associateStatement is entered.
func (s *BasePMLParserListener) EnterAssociateStatement(ctx *AssociateStatementContext) {}

// ExitAssociateStatement is called when production associateStatement is exited.
func (s *BasePMLParserListener) ExitAssociateStatement(ctx *AssociateStatementContext) {}

// EnterDissociateStatement is called when production dissociateStatement is entered.
func (s *BasePMLParserListener) EnterDissociateStatement(ctx *DissociateStatementContext) {}

// ExitDissociateStatement is called when production dissociateStatement is exited.
func (s *BasePMLParserListener) ExitDissociateStatement(ctx *DissociateStatementContext) {}

// EnterSetResourceAccessRightsStatement is called when production setResourceAccessRightsStatement is entered.
func (s *BasePMLParserListener) EnterSetResourceAccessRightsStatement(ctx *SetResourceAccessRightsStatementContext) {
}

// ExitSetResourceAccessRightsStatement is called when production setResourceAccessRightsStatement is exited.
func (s *BasePMLParserListener) ExitSetResourceAccessRightsStatement(ctx *SetResourceAccessRightsStatementContext) {
}

// EnterDeleteStatement is called when production deleteStatement is entered.
func (s *BasePMLParserListener) EnterDeleteStatement(ctx *DeleteStatementContext) {}

// ExitDeleteStatement is called when production deleteStatement is exited.
func (s *BasePMLParserListener) ExitDeleteStatement(ctx *DeleteStatementContext) {}

// EnterDeleteNode is called when production DeleteNode is entered.
func (s *BasePMLParserListener) EnterDeleteNode(ctx *DeleteNodeContext) {}

// ExitDeleteNode is called when production DeleteNode is exited.
func (s *BasePMLParserListener) ExitDeleteNode(ctx *DeleteNodeContext) {}

// EnterDeleteObligation is called when production DeleteObligation is entered.
func (s *BasePMLParserListener) EnterDeleteObligation(ctx *DeleteObligationContext) {}

// ExitDeleteObligation is called when production DeleteObligation is exited.
func (s *BasePMLParserListener) ExitDeleteObligation(ctx *DeleteObligationContext) {}

// EnterDeleteProhibition is called when production DeleteProhibition is entered.
func (s *BasePMLParserListener) EnterDeleteProhibition(ctx *DeleteProhibitionContext) {}

// ExitDeleteProhibition is called when production DeleteProhibition is exited.
func (s *BasePMLParserListener) ExitDeleteProhibition(ctx *DeleteProhibitionContext) {}

// EnterDeleteOperation is called when production DeleteOperation is entered.
func (s *BasePMLParserListener) EnterDeleteOperation(ctx *DeleteOperationContext) {}

// ExitDeleteOperation is called when production DeleteOperation is exited.
func (s *BasePMLParserListener) ExitDeleteOperation(ctx *DeleteOperationContext) {}

// EnterVarDeclaration is called when production VarDeclaration is entered.
func (s *BasePMLParserListener) EnterVarDeclaration(ctx *VarDeclarationContext) {}

// ExitVarDeclaration is called when production VarDeclaration is exited.
func (s *BasePMLParserListener) ExitVarDeclaration(ctx *VarDeclarationContext) {}

// EnterShortDeclaration is called when production ShortDeclaration is entered.
func (s *BasePMLParserListener) EnterShortDeclaration(ctx *ShortDeclarationContext) {}

// ExitShortDeclaration is called when production ShortDeclaration is exited.
func (s *BasePMLParserListener) ExitShortDeclaration(ctx *ShortDeclarationContext) {}

// EnterVarSpec is called when production varSpec is entered.
func (s *BasePMLParserListener) EnterVarSpec(ctx *VarSpecContext) {}

// ExitVarSpec is called when production varSpec is exited.
func (s *BasePMLParserListener) ExitVarSpec(ctx *VarSpecContext) {}

// EnterVariableAssignmentStatement is called when production variableAssignmentStatement is entered.
func (s *BasePMLParserListener) EnterVariableAssignmentStatement(ctx *VariableAssignmentStatementContext) {
}

// ExitVariableAssignmentStatement is called when production variableAssignmentStatement is exited.
func (s *BasePMLParserListener) ExitVariableAssignmentStatement(ctx *VariableAssignmentStatementContext) {
}

// EnterAdminOpDefinitionStatement is called when production adminOpDefinitionStatement is entered.
func (s *BasePMLParserListener) EnterAdminOpDefinitionStatement(ctx *AdminOpDefinitionStatementContext) {
}

// ExitAdminOpDefinitionStatement is called when production adminOpDefinitionStatement is exited.
func (s *BasePMLParserListener) ExitAdminOpDefinitionStatement(ctx *AdminOpDefinitionStatementContext) {
}

// EnterQueryOpDefinitionStatement is called when production queryOpDefinitionStatement is entered.
func (s *BasePMLParserListener) EnterQueryOpDefinitionStatement(ctx *QueryOpDefinitionStatementContext) {
}

// ExitQueryOpDefinitionStatement is called when production queryOpDefinitionStatement is exited.
func (s *BasePMLParserListener) ExitQueryOpDefinitionStatement(ctx *QueryOpDefinitionStatementContext) {
}

// EnterResourceOpDefinitionStatement is called when production resourceOpDefinitionStatement is entered.
func (s *BasePMLParserListener) EnterResourceOpDefinitionStatement(ctx *ResourceOpDefinitionStatementContext) {
}

// ExitResourceOpDefinitionStatement is called when production resourceOpDefinitionStatement is exited.
func (s *BasePMLParserListener) ExitResourceOpDefinitionStatement(ctx *ResourceOpDefinitionStatementContext) {
}

// EnterRoutineDefinitionStatement is called when production routineDefinitionStatement is entered.
func (s *BasePMLParserListener) EnterRoutineDefinitionStatement(ctx *RoutineDefinitionStatementContext) {
}

// ExitRoutineDefinitionStatement is called when production routineDefinitionStatement is exited.
func (s *BasePMLParserListener) ExitRoutineDefinitionStatement(ctx *RoutineDefinitionStatementContext) {
}

// EnterFunctionDefinitionStatement is called when production functionDefinitionStatement is entered.
func (s *BasePMLParserListener) EnterFunctionDefinitionStatement(ctx *FunctionDefinitionStatementContext) {
}

// ExitFunctionDefinitionStatement is called when production functionDefinitionStatement is exited.
func (s *BasePMLParserListener) ExitFunctionDefinitionStatement(ctx *FunctionDefinitionStatementContext) {
}

// EnterAdminOpSignature is called when production adminOpSignature is entered.
func (s *BasePMLParserListener) EnterAdminOpSignature(ctx *AdminOpSignatureContext) {}

// ExitAdminOpSignature is called when production adminOpSignature is exited.
func (s *BasePMLParserListener) ExitAdminOpSignature(ctx *AdminOpSignatureContext) {}

// EnterQueryOpSignature is called when production queryOpSignature is entered.
func (s *BasePMLParserListener) EnterQueryOpSignature(ctx *QueryOpSignatureContext) {}

// ExitQueryOpSignature is called when production queryOpSignature is exited.
func (s *BasePMLParserListener) ExitQueryOpSignature(ctx *QueryOpSignatureContext) {}

// EnterResourceOpSignature is called when production resourceOpSignature is entered.
func (s *BasePMLParserListener) EnterResourceOpSignature(ctx *ResourceOpSignatureContext) {}

// ExitResourceOpSignature is called when production resourceOpSignature is exited.
func (s *BasePMLParserListener) ExitResourceOpSignature(ctx *ResourceOpSignatureContext) {}

// EnterRoutineSignature is called when production routineSignature is entered.
func (s *BasePMLParserListener) EnterRoutineSignature(ctx *RoutineSignatureContext) {}

// ExitRoutineSignature is called when production routineSignature is exited.
func (s *BasePMLParserListener) ExitRoutineSignature(ctx *RoutineSignatureContext) {}

// EnterFunctionSignature is called when production functionSignature is entered.
func (s *BasePMLParserListener) EnterFunctionSignature(ctx *FunctionSignatureContext) {}

// ExitFunctionSignature is called when production functionSignature is exited.
func (s *BasePMLParserListener) ExitFunctionSignature(ctx *FunctionSignatureContext) {}

// EnterEventCtxAnnotation is called when production EventCtxAnnotation is entered.
func (s *BasePMLParserListener) EnterEventCtxAnnotation(ctx *EventCtxAnnotationContext) {}

// ExitEventCtxAnnotation is called when production EventCtxAnnotation is exited.
func (s *BasePMLParserListener) ExitEventCtxAnnotation(ctx *EventCtxAnnotationContext) {}

// EnterReqCapAnnotation is called when production ReqCapAnnotation is entered.
func (s *BasePMLParserListener) EnterReqCapAnnotation(ctx *ReqCapAnnotationContext) {}

// ExitReqCapAnnotation is called when production ReqCapAnnotation is exited.
func (s *BasePMLParserListener) ExitReqCapAnnotation(ctx *ReqCapAnnotationContext) {}

// EnterEventCtxArgs is called when production eventCtxArgs is entered.
func (s *BasePMLParserListener) EnterEventCtxArgs(ctx *EventCtxArgsContext) {}

// ExitEventCtxArgs is called when production eventCtxArgs is exited.
func (s *BasePMLParserListener) ExitEventCtxArgs(ctx *EventCtxArgsContext) {}

// EnterEventCtxArg is called when production eventCtxArg is entered.
func (s *BasePMLParserListener) EnterEventCtxArg(ctx *EventCtxArgContext) {}

// ExitEventCtxArg is called when production eventCtxArg is exited.
func (s *BasePMLParserListener) ExitEventCtxArg(ctx *EventCtxArgContext) {}

// EnterReqCap is called when production reqCap is entered.
func (s *BasePMLParserListener) EnterReqCap(ctx *ReqCapContext) {}

// ExitReqCap is called when production reqCap is exited.
func (s *BasePMLParserListener) ExitReqCap(ctx *ReqCapContext) {}

// EnterOperationFormalParamList is called when production operationFormalParamList is entered.
func (s *BasePMLParserListener) EnterOperationFormalParamList(ctx *OperationFormalParamListContext) {}

// ExitOperationFormalParamList is called when production operationFormalParamList is exited.
func (s *BasePMLParserListener) ExitOperationFormalParamList(ctx *OperationFormalParamListContext) {}

// EnterOperationFormalParam is called when production operationFormalParam is entered.
func (s *BasePMLParserListener) EnterOperationFormalParam(ctx *OperationFormalParamContext) {}

// ExitOperationFormalParam is called when production operationFormalParam is exited.
func (s *BasePMLParserListener) ExitOperationFormalParam(ctx *OperationFormalParamContext) {}

// EnterFormalParamList is called when production formalParamList is entered.
func (s *BasePMLParserListener) EnterFormalParamList(ctx *FormalParamListContext) {}

// ExitFormalParamList is called when production formalParamList is exited.
func (s *BasePMLParserListener) ExitFormalParamList(ctx *FormalParamListContext) {}

// EnterFormalParam is called when production formalParam is entered.
func (s *BasePMLParserListener) EnterFormalParam(ctx *FormalParamContext) {}

// ExitFormalParam is called when production formalParam is exited.
func (s *BasePMLParserListener) ExitFormalParam(ctx *FormalParamContext) {}

// EnterReturnStatement is called when production returnStatement is entered.
func (s *BasePMLParserListener) EnterReturnStatement(ctx *ReturnStatementContext) {}

// ExitReturnStatement is called when production returnStatement is exited.
func (s *BasePMLParserListener) ExitReturnStatement(ctx *ReturnStatementContext) {}

// EnterRequireStatement is called when production requireStatement is entered.
func (s *BasePMLParserListener) EnterRequireStatement(ctx *RequireStatementContext) {}

// ExitRequireStatement is called when production requireStatement is exited.
func (s *BasePMLParserListener) ExitRequireStatement(ctx *RequireStatementContext) {}

// EnterBasicStatementBlock is called when production basicStatementBlock is entered.
func (s *BasePMLParserListener) EnterBasicStatementBlock(ctx *BasicStatementBlockContext) {}

// ExitBasicStatementBlock is called when production basicStatementBlock is exited.
func (s *BasePMLParserListener) ExitBasicStatementBlock(ctx *BasicStatementBlockContext) {}

// EnterIdArr is called when production idArr is entered.
func (s *BasePMLParserListener) EnterIdArr(ctx *IdArrContext) {}

// ExitIdArr is called when production idArr is exited.
func (s *BasePMLParserListener) ExitIdArr(ctx *IdArrContext) {}

// EnterOperationInvokeStatement is called when production operationInvokeStatement is entered.
func (s *BasePMLParserListener) EnterOperationInvokeStatement(ctx *OperationInvokeStatementContext) {}

// ExitOperationInvokeStatement is called when production operationInvokeStatement is exited.
func (s *BasePMLParserListener) ExitOperationInvokeStatement(ctx *OperationInvokeStatementContext) {}

// EnterForeachStatement is called when production foreachStatement is entered.
func (s *BasePMLParserListener) EnterForeachStatement(ctx *ForeachStatementContext) {}

// ExitForeachStatement is called when production foreachStatement is exited.
func (s *BasePMLParserListener) ExitForeachStatement(ctx *ForeachStatementContext) {}

// EnterBreakStatement is called when production breakStatement is entered.
func (s *BasePMLParserListener) EnterBreakStatement(ctx *BreakStatementContext) {}

// ExitBreakStatement is called when production breakStatement is exited.
func (s *BasePMLParserListener) ExitBreakStatement(ctx *BreakStatementContext) {}

// EnterContinueStatement is called when production continueStatement is entered.
func (s *BasePMLParserListener) EnterContinueStatement(ctx *ContinueStatementContext) {}

// ExitContinueStatement is called when production continueStatement is exited.
func (s *BasePMLParserListener) ExitContinueStatement(ctx *ContinueStatementContext) {}

// EnterIfStatement is called when production ifStatement is entered.
func (s *BasePMLParserListener) EnterIfStatement(ctx *IfStatementContext) {}

// ExitIfStatement is called when production ifStatement is exited.
func (s *BasePMLParserListener) ExitIfStatement(ctx *IfStatementContext) {}

// EnterElseIfStatement is called when production elseIfStatement is entered.
func (s *BasePMLParserListener) EnterElseIfStatement(ctx *ElseIfStatementContext) {}

// ExitElseIfStatement is called when production elseIfStatement is exited.
func (s *BasePMLParserListener) ExitElseIfStatement(ctx *ElseIfStatementContext) {}

// EnterElseStatement is called when production elseStatement is entered.
func (s *BasePMLParserListener) EnterElseStatement(ctx *ElseStatementContext) {}

// ExitElseStatement is called when production elseStatement is exited.
func (s *BasePMLParserListener) ExitElseStatement(ctx *ElseStatementContext) {}

// EnterStringType is called when production StringType is entered.
func (s *BasePMLParserListener) EnterStringType(ctx *StringTypeContext) {}

// ExitStringType is called when production StringType is exited.
func (s *BasePMLParserListener) ExitStringType(ctx *StringTypeContext) {}

// EnterBooleanType is called when production BooleanType is entered.
func (s *BasePMLParserListener) EnterBooleanType(ctx *BooleanTypeContext) {}

// ExitBooleanType is called when production BooleanType is exited.
func (s *BasePMLParserListener) ExitBooleanType(ctx *BooleanTypeContext) {}

// EnterInt64Type is called when production Int64Type is entered.
func (s *BasePMLParserListener) EnterInt64Type(ctx *Int64TypeContext) {}

// ExitInt64Type is called when production Int64Type is exited.
func (s *BasePMLParserListener) ExitInt64Type(ctx *Int64TypeContext) {}

// EnterArrayVarType is called when production ArrayVarType is entered.
func (s *BasePMLParserListener) EnterArrayVarType(ctx *ArrayVarTypeContext) {}

// ExitArrayVarType is called when production ArrayVarType is exited.
func (s *BasePMLParserListener) ExitArrayVarType(ctx *ArrayVarTypeContext) {}

// EnterMapVarType is called when production MapVarType is entered.
func (s *BasePMLParserListener) EnterMapVarType(ctx *MapVarTypeContext) {}

// ExitMapVarType is called when production MapVarType is exited.
func (s *BasePMLParserListener) ExitMapVarType(ctx *MapVarTypeContext) {}

// EnterAnyType is called when production AnyType is entered.
func (s *BasePMLParserListener) EnterAnyType(ctx *AnyTypeContext) {}

// ExitAnyType is called when production AnyType is exited.
func (s *BasePMLParserListener) ExitAnyType(ctx *AnyTypeContext) {}

// EnterMapType is called when production mapType is entered.
func (s *BasePMLParserListener) EnterMapType(ctx *MapTypeContext) {}

// ExitMapType is called when production mapType is exited.
func (s *BasePMLParserListener) ExitMapType(ctx *MapTypeContext) {}

// EnterArrayType is called when production arrayType is entered.
func (s *BasePMLParserListener) EnterArrayType(ctx *ArrayTypeContext) {}

// ExitArrayType is called when production arrayType is exited.
func (s *BasePMLParserListener) ExitArrayType(ctx *ArrayTypeContext) {}

// EnterNegateExpression is called when production NegateExpression is entered.
func (s *BasePMLParserListener) EnterNegateExpression(ctx *NegateExpressionContext) {}

// ExitNegateExpression is called when production NegateExpression is exited.
func (s *BasePMLParserListener) ExitNegateExpression(ctx *NegateExpressionContext) {}

// EnterPlusExpression is called when production PlusExpression is entered.
func (s *BasePMLParserListener) EnterPlusExpression(ctx *PlusExpressionContext) {}

// ExitPlusExpression is called when production PlusExpression is exited.
func (s *BasePMLParserListener) ExitPlusExpression(ctx *PlusExpressionContext) {}

// EnterLogicalAndExpression is called when production LogicalAndExpression is entered.
func (s *BasePMLParserListener) EnterLogicalAndExpression(ctx *LogicalAndExpressionContext) {}

// ExitLogicalAndExpression is called when production LogicalAndExpression is exited.
func (s *BasePMLParserListener) ExitLogicalAndExpression(ctx *LogicalAndExpressionContext) {}

// EnterOperationInvokeExpression is called when production OperationInvokeExpression is entered.
func (s *BasePMLParserListener) EnterOperationInvokeExpression(ctx *OperationInvokeExpressionContext) {
}

// ExitOperationInvokeExpression is called when production OperationInvokeExpression is exited.
func (s *BasePMLParserListener) ExitOperationInvokeExpression(ctx *OperationInvokeExpressionContext) {
}

// EnterVariableReferenceExpression is called when production VariableReferenceExpression is entered.
func (s *BasePMLParserListener) EnterVariableReferenceExpression(ctx *VariableReferenceExpressionContext) {
}

// ExitVariableReferenceExpression is called when production VariableReferenceExpression is exited.
func (s *BasePMLParserListener) ExitVariableReferenceExpression(ctx *VariableReferenceExpressionContext) {
}

// EnterLiteralExpression is called when production LiteralExpression is entered.
func (s *BasePMLParserListener) EnterLiteralExpression(ctx *LiteralExpressionContext) {}

// ExitLiteralExpression is called when production LiteralExpression is exited.
func (s *BasePMLParserListener) ExitLiteralExpression(ctx *LiteralExpressionContext) {}

// EnterLogicalOrExpression is called when production LogicalOrExpression is entered.
func (s *BasePMLParserListener) EnterLogicalOrExpression(ctx *LogicalOrExpressionContext) {}

// ExitLogicalOrExpression is called when production LogicalOrExpression is exited.
func (s *BasePMLParserListener) ExitLogicalOrExpression(ctx *LogicalOrExpressionContext) {}

// EnterParenExpression is called when production ParenExpression is entered.
func (s *BasePMLParserListener) EnterParenExpression(ctx *ParenExpressionContext) {}

// ExitParenExpression is called when production ParenExpression is exited.
func (s *BasePMLParserListener) ExitParenExpression(ctx *ParenExpressionContext) {}

// EnterIndexExpression is called when production IndexExpression is entered.
func (s *BasePMLParserListener) EnterIndexExpression(ctx *IndexExpressionContext) {}

// ExitIndexExpression is called when production IndexExpression is exited.
func (s *BasePMLParserListener) ExitIndexExpression(ctx *IndexExpressionContext) {}

// EnterEqualsExpression is called when production EqualsExpression is entered.
func (s *BasePMLParserListener) EnterEqualsExpression(ctx *EqualsExpressionContext) {}

// ExitEqualsExpression is called when production EqualsExpression is exited.
func (s *BasePMLParserListener) ExitEqualsExpression(ctx *EqualsExpressionContext) {}

// EnterExpressionList is called when production expressionList is entered.
func (s *BasePMLParserListener) EnterExpressionList(ctx *ExpressionListContext) {}

// ExitExpressionList is called when production expressionList is exited.
func (s *BasePMLParserListener) ExitExpressionList(ctx *ExpressionListContext) {}

// EnterStringLiteral is called when production StringLiteral is entered.
func (s *BasePMLParserListener) EnterStringLiteral(ctx *StringLiteralContext) {}

// ExitStringLiteral is called when production StringLiteral is exited.
func (s *BasePMLParserListener) ExitStringLiteral(ctx *StringLiteralContext) {}

// EnterInt64Literal is called when production Int64Literal is entered.
func (s *BasePMLParserListener) EnterInt64Literal(ctx *Int64LiteralContext) {}

// ExitInt64Literal is called when production Int64Literal is exited.
func (s *BasePMLParserListener) ExitInt64Literal(ctx *Int64LiteralContext) {}

// EnterBoolLiteral is called when production BoolLiteral is entered.
func (s *BasePMLParserListener) EnterBoolLiteral(ctx *BoolLiteralContext) {}

// ExitBoolLiteral is called when production BoolLiteral is exited.
func (s *BasePMLParserListener) ExitBoolLiteral(ctx *BoolLiteralContext) {}

// EnterArrayLiteral is called when production ArrayLiteral is entered.
func (s *BasePMLParserListener) EnterArrayLiteral(ctx *ArrayLiteralContext) {}

// ExitArrayLiteral is called when production ArrayLiteral is exited.
func (s *BasePMLParserListener) ExitArrayLiteral(ctx *ArrayLiteralContext) {}

// EnterMapLiteral is called when production MapLiteral is entered.
func (s *BasePMLParserListener) EnterMapLiteral(ctx *MapLiteralContext) {}

// ExitMapLiteral is called when production MapLiteral is exited.
func (s *BasePMLParserListener) ExitMapLiteral(ctx *MapLiteralContext) {}

// EnterInt64Lit is called when production int64Lit is entered.
func (s *BasePMLParserListener) EnterInt64Lit(ctx *Int64LitContext) {}

// ExitInt64Lit is called when production int64Lit is exited.
func (s *BasePMLParserListener) ExitInt64Lit(ctx *Int64LitContext) {}

// EnterStringLit is called when production stringLit is entered.
func (s *BasePMLParserListener) EnterStringLit(ctx *StringLitContext) {}

// ExitStringLit is called when production stringLit is exited.
func (s *BasePMLParserListener) ExitStringLit(ctx *StringLitContext) {}

// EnterBoolLit is called when production boolLit is entered.
func (s *BasePMLParserListener) EnterBoolLit(ctx *BoolLitContext) {}

// ExitBoolLit is called when production boolLit is exited.
func (s *BasePMLParserListener) ExitBoolLit(ctx *BoolLitContext) {}

// EnterArrayLit is called when production arrayLit is entered.
func (s *BasePMLParserListener) EnterArrayLit(ctx *ArrayLitContext) {}

// ExitArrayLit is called when production arrayLit is exited.
func (s *BasePMLParserListener) ExitArrayLit(ctx *ArrayLitContext) {}

// EnterStringArrayLit is called when production stringArrayLit is entered.
func (s *BasePMLParserListener) EnterStringArrayLit(ctx *StringArrayLitContext) {}

// ExitStringArrayLit is called when production stringArrayLit is exited.
func (s *BasePMLParserListener) ExitStringArrayLit(ctx *StringArrayLitContext) {}

// EnterMapLit is called when production mapLit is entered.
func (s *BasePMLParserListener) EnterMapLit(ctx *MapLitContext) {}

// ExitMapLit is called when production mapLit is exited.
func (s *BasePMLParserListener) ExitMapLit(ctx *MapLitContext) {}

// EnterElement is called when production element is entered.
func (s *BasePMLParserListener) EnterElement(ctx *ElementContext) {}

// ExitElement is called when production element is exited.
func (s *BasePMLParserListener) ExitElement(ctx *ElementContext) {}

// EnterVariableReference is called when production variableReference is entered.
func (s *BasePMLParserListener) EnterVariableReference(ctx *VariableReferenceContext) {}

// ExitVariableReference is called when production variableReference is exited.
func (s *BasePMLParserListener) ExitVariableReference(ctx *VariableReferenceContext) {}

// EnterBracketIndex is called when production BracketIndex is entered.
func (s *BasePMLParserListener) EnterBracketIndex(ctx *BracketIndexContext) {}

// ExitBracketIndex is called when production BracketIndex is exited.
func (s *BasePMLParserListener) ExitBracketIndex(ctx *BracketIndexContext) {}

// EnterDotIndex is called when production DotIndex is entered.
func (s *BasePMLParserListener) EnterDotIndex(ctx *DotIndexContext) {}

// ExitDotIndex is called when production DotIndex is exited.
func (s *BasePMLParserListener) ExitDotIndex(ctx *DotIndexContext) {}

// EnterOperationInvoke is called when production operationInvoke is entered.
func (s *BasePMLParserListener) EnterOperationInvoke(ctx *OperationInvokeContext) {}

// ExitOperationInvoke is called when production operationInvoke is exited.
func (s *BasePMLParserListener) ExitOperationInvoke(ctx *OperationInvokeContext) {}

// EnterOperationInvokeArgs is called when production operationInvokeArgs is entered.
func (s *BasePMLParserListener) EnterOperationInvokeArgs(ctx *OperationInvokeArgsContext) {}

// ExitOperationInvokeArgs is called when production operationInvokeArgs is exited.
func (s *BasePMLParserListener) ExitOperationInvokeArgs(ctx *OperationInvokeArgsContext) {}

// EnterOperationInvokeArg is called when production operationInvokeArg is entered.
func (s *BasePMLParserListener) EnterOperationInvokeArg(ctx *OperationInvokeArgContext) {}

// ExitOperationInvokeArg is called when production operationInvokeArg is exited.
func (s *BasePMLParserListener) ExitOperationInvokeArg(ctx *OperationInvokeArgContext) {}

// EnterIdIndex is called when production idIndex is entered.
func (s *BasePMLParserListener) EnterIdIndex(ctx *IdIndexContext) {}

// ExitIdIndex is called when production idIndex is exited.
func (s *BasePMLParserListener) ExitIdIndex(ctx *IdIndexContext) {}

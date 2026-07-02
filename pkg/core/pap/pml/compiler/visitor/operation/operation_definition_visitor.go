package operation

import (
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmladmin "github.com/jtejido/ngac/pkg/core/pap/pml/operation/admin"
	pmlfunc "github.com/jtejido/ngac/pkg/core/pap/pml/operation/basic"
	pmlquery "github.com/jtejido/ngac/pkg/core/pap/pml/operation/query"
	pmlresource "github.com/jtejido/ngac/pkg/core/pap/pml/operation/resource"
	pmlroutine "github.com/jtejido/ngac/pkg/core/pap/pml/operation/routine"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	basicstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type OperationDefinitionVisitor struct {
	visitorCtx                *pmlcontext.VisitorContext
	operationSignatureVisitor OperationSignatureVisitor
}

func NewOperationDefinitionVisitor(visitorCtx *pmlcontext.VisitorContext, operationSignatureVisitor OperationSignatureVisitor) OperationDefinitionVisitor {
	return OperationDefinitionVisitor{
		visitorCtx:                visitorCtx,
		operationSignatureVisitor: operationSignatureVisitor,
	}
}

func (v OperationDefinitionVisitor) VisitAdminOpDefinitionStatement(ctx *pmlantlr.AdminOpDefinitionStatementContext) (statement.PMLStatement, error) {
	signature, err := v.operationSignatureVisitor.VisitAdminOpSignature(ctx.AdminOpSignature().(*pmlantlr.AdminOpSignatureContext))
	if err != nil {
		return nil, err
	}
	body, err := ParseStatementBlock(v.visitorCtx, ctx.StatementBlock().(*pmlantlr.StatementBlockContext), signature.ReturnType(), signature.FormalParameters())
	if err != nil {
		return nil, err
	}
	op := pmladmin.NewPMLStmtsAdminOperationWithEvents(signature.Name(), signature.ReturnType(), signature.FormalParameters(), signature.EventParameters(), signature.RequiredCapabilities(), body)
	return statementoperation.NewAdminOpDefinitionStatement(op), nil
}

func (v OperationDefinitionVisitor) VisitResourceOpDefinitionStatement(ctx *pmlantlr.ResourceOpDefinitionStatementContext) (statement.PMLStatement, error) {
	signature, err := v.operationSignatureVisitor.VisitResourceOpSignature(ctx.ResourceOpSignature().(*pmlantlr.ResourceOpSignatureContext))
	if err != nil {
		return nil, err
	}
	body := statement.NewPMLStatementBlock()
	if ctx.BasicStatementBlock() != nil {
		body, err = ParseBasicStatementBlock(v.visitorCtx.CopyFunctionsAndQueriesOnly(), ctx.BasicStatementBlock().(*pmlantlr.BasicStatementBlockContext), signature.ReturnType(), signature.FormalParameters(), true)
		if err != nil {
			return nil, err
		}
	}
	op := pmlresource.NewPMLStmtsResourceOperationWithEvents(signature.Name(), signature.ReturnType(), signature.FormalParameters(), signature.EventParameters(), signature.RequiredCapabilities(), body)
	return statementoperation.NewResourceOpDefinitionStatement(op), nil
}

func (v OperationDefinitionVisitor) VisitRoutineDefinitionStatement(ctx *pmlantlr.RoutineDefinitionStatementContext) (statement.PMLStatement, error) {
	signature, err := v.operationSignatureVisitor.VisitRoutineSignature(ctx.RoutineSignature().(*pmlantlr.RoutineSignatureContext))
	if err != nil {
		return nil, err
	}
	body, err := ParseStatementBlock(v.visitorCtx, ctx.StatementBlock().(*pmlantlr.StatementBlockContext), signature.ReturnType(), signature.FormalParameters())
	if err != nil {
		return nil, err
	}
	op := pmlroutine.NewPMLStmtsRoutine(signature.Name(), signature.ReturnType(), signature.FormalParameters(), body)
	return statementoperation.NewRoutineDefinitionStatement(op), nil
}

func (v OperationDefinitionVisitor) VisitFunctionDefinitionStatement(ctx *pmlantlr.FunctionDefinitionStatementContext) (statement.PMLStatement, error) {
	signature, err := v.operationSignatureVisitor.VisitFunctionSignature(ctx.FunctionSignature().(*pmlantlr.FunctionSignatureContext))
	if err != nil {
		return nil, err
	}
	body, err := ParseBasicStatementBlock(v.visitorCtx, ctx.BasicStatementBlock().(*pmlantlr.BasicStatementBlockContext), signature.ReturnType(), signature.FormalParameters(), false)
	if err != nil {
		return nil, err
	}
	op := pmlfunc.NewPMLStmtsFunctionOperation(signature.Name(), signature.ReturnType(), signature.FormalParameters(), body)
	return basicstatement.NewFunctionDefinitionStatement(op), nil
}

func (v OperationDefinitionVisitor) VisitQueryOpDefinitionStatement(ctx *pmlantlr.QueryOpDefinitionStatementContext) (statement.PMLStatement, error) {
	signature, err := v.operationSignatureVisitor.VisitQueryOpSignature(ctx.QueryOpSignature().(*pmlantlr.QueryOpSignatureContext))
	if err != nil {
		return nil, err
	}
	body, err := ParseBasicStatementBlock(v.visitorCtx.CopyFunctionsAndQueriesOnly(), ctx.BasicStatementBlock().(*pmlantlr.BasicStatementBlockContext), signature.ReturnType(), signature.FormalParameters(), true)
	if err != nil {
		return nil, err
	}
	op := pmlquery.NewPMLStmtsQueryOperationWithEvents(signature.Name(), signature.ReturnType(), signature.FormalParameters(), signature.EventParameters(), signature.RequiredCapabilities(), body)
	return statementoperation.NewQueryOperationDefinitionStatement(op), nil
}

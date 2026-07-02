package visitor

import (
	"fmt"

	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	operationvisitor "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type StatementVisitor struct {
	PMLBaseVisitor
}

func NewStatementVisitor(visitorCtx *pmlcontext.VisitorContext) StatementVisitor {
	return StatementVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v StatementVisitor) VisitStatement(ctx *pmlantlr.StatementContext) (statement.PMLStatement, error) {
	if basicCtx := ctx.BasicStatement(); basicCtx != nil {
		return v.VisitBasicStatement(basicCtx.(*pmlantlr.BasicStatementContext))
	}
	adminCtx := ctx.AdminOperationStatement()
	if adminCtx == nil {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "unsupported statement")
	}
	return v.VisitAdminOperationStatement(adminCtx.(*pmlantlr.AdminOperationStatementContext))
}

func (v StatementVisitor) VisitAdminOperationStatement(ctx *pmlantlr.AdminOperationStatementContext) (statement.PMLStatement, error) {
	opDefVisitor := operationvisitor.NewOperationDefinitionVisitor(v.visitorCtx, operationvisitor.NewOperationSignatureVisitor(v.visitorCtx, false))

	switch {
	case ctx.CreatePolicyStatement() != nil:
		return NewCreatePolicyStmtVisitor(v.visitorCtx).VisitCreatePolicyStatement(ctx.CreatePolicyStatement().(*pmlantlr.CreatePolicyStatementContext))
	case ctx.CreateNonPCStatement() != nil:
		return NewCreateNonPCStmtVisitor(v.visitorCtx).VisitCreateNonPCStatement(ctx.CreateNonPCStatement().(*pmlantlr.CreateNonPCStatementContext))
	case ctx.CreateObligationStatement() != nil:
		return NewCreateObligationStmtVisitor(v.visitorCtx).VisitCreateObligationStatement(ctx.CreateObligationStatement().(*pmlantlr.CreateObligationStatementContext))
	case ctx.CreateProhibitionStatement() != nil:
		return NewCreateProhibitionStmtVisitor(v.visitorCtx).VisitCreateProhibitionStatement(ctx.CreateProhibitionStatement().(*pmlantlr.CreateProhibitionStatementContext))
	case ctx.AdminOpDefinitionStatement() != nil:
		return opDefVisitor.VisitAdminOpDefinitionStatement(ctx.AdminOpDefinitionStatement().(*pmlantlr.AdminOpDefinitionStatementContext))
	case ctx.AssignStatement() != nil:
		return NewAssignStmtVisitor(v.visitorCtx).VisitAssignStatement(ctx.AssignStatement().(*pmlantlr.AssignStatementContext))
	case ctx.DeassignStatement() != nil:
		return NewDeassignStmtVisitor(v.visitorCtx).VisitDeassignStatement(ctx.DeassignStatement().(*pmlantlr.DeassignStatementContext))
	case ctx.AssociateStatement() != nil:
		return NewAssociateStmtVisitor(v.visitorCtx).VisitAssociateStatement(ctx.AssociateStatement().(*pmlantlr.AssociateStatementContext))
	case ctx.DissociateStatement() != nil:
		return NewDissociateStmtVisitor(v.visitorCtx).VisitDissociateStatement(ctx.DissociateStatement().(*pmlantlr.DissociateStatementContext))
	case ctx.SetNodePropertiesStatement() != nil:
		return NewSetNodePropertiesStmtVisitor(v.visitorCtx).VisitSetNodePropertiesStatement(ctx.SetNodePropertiesStatement().(*pmlantlr.SetNodePropertiesStatementContext))
	case ctx.SetResourceAccessRightsStatement() != nil:
		return NewSetResourceAccessRightsStmtVisitor(v.visitorCtx).VisitSetResourceAccessRightsStatement(ctx.SetResourceAccessRightsStatement().(*pmlantlr.SetResourceAccessRightsStatementContext))
	case ctx.DeleteStatement() != nil:
		return NewDeleteStmtVisitor(v.visitorCtx).VisitDeleteStatement(ctx.DeleteStatement().(*pmlantlr.DeleteStatementContext))
	case ctx.ResourceOpDefinitionStatement() != nil:
		return opDefVisitor.VisitResourceOpDefinitionStatement(ctx.ResourceOpDefinitionStatement().(*pmlantlr.ResourceOpDefinitionStatementContext))
	case ctx.RoutineDefinitionStatement() != nil:
		return opDefVisitor.VisitRoutineDefinitionStatement(ctx.RoutineDefinitionStatement().(*pmlantlr.RoutineDefinitionStatementContext))
	case ctx.QueryOpDefinitionStatement() != nil:
		return opDefVisitor.VisitQueryOpDefinitionStatement(ctx.QueryOpDefinitionStatement().(*pmlantlr.QueryOpDefinitionStatementContext))
	default:
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "admin operation statements are not implemented yet")
	}
}

func (v StatementVisitor) VisitBasicStatement(ctx *pmlantlr.BasicStatementContext) (statement.PMLStatement, error) {
	switch {
	case ctx.VariableAssignmentStatement() != nil:
		return NewVarStmtVisitor(v.visitorCtx).VisitVariableAssignmentStatement(ctx.VariableAssignmentStatement().(*pmlantlr.VariableAssignmentStatementContext))
	case ctx.VariableDeclarationStatement() != nil:
		switch typed := ctx.VariableDeclarationStatement().(type) {
		case *pmlantlr.VarDeclarationContext:
			return NewVarStmtVisitor(v.visitorCtx).VisitVarDeclaration(typed)
		case *pmlantlr.ShortDeclarationContext:
			return NewVarStmtVisitor(v.visitorCtx).VisitShortDeclaration(typed)
		default:
			return nil, fmt.Errorf("unknown variable declaration context %T", typed)
		}
	case ctx.ForeachStatement() != nil:
		return NewForeachStmtVisitor(v.visitorCtx).VisitForeachStatement(ctx.ForeachStatement().(*pmlantlr.ForeachStatementContext))
	case ctx.ReturnStatement() != nil:
		return NewOperationReturnStmtVisitor(v.visitorCtx).VisitReturnStatement(ctx.ReturnStatement().(*pmlantlr.ReturnStatementContext))
	case ctx.BreakStatement() != nil:
		return NewBreakStmtVisitor(v.visitorCtx).VisitBreakStatement(ctx.BreakStatement().(*pmlantlr.BreakStatementContext))
	case ctx.ContinueStatement() != nil:
		return NewContinueStmtVisitor(v.visitorCtx).VisitContinueStatement(ctx.ContinueStatement().(*pmlantlr.ContinueStatementContext))
	case ctx.OperationInvokeStatement() != nil:
		return NewOperationInvokeStmtVisitor(v.visitorCtx).VisitOperationInvokeStatement(ctx.OperationInvokeStatement().(*pmlantlr.OperationInvokeStatementContext))
	case ctx.IfStatement() != nil:
		return NewIfStmtVisitor(v.visitorCtx).VisitIfStatement(ctx.IfStatement().(*pmlantlr.IfStatementContext))
	case ctx.FunctionDefinitionStatement() != nil:
		opDefVisitor := operationvisitor.NewOperationDefinitionVisitor(v.visitorCtx, operationvisitor.NewOperationSignatureVisitor(v.visitorCtx, false))
		return opDefVisitor.VisitFunctionDefinitionStatement(ctx.FunctionDefinitionStatement().(*pmlantlr.FunctionDefinitionStatementContext))
	case ctx.RequireStatement() != nil:
		return operationvisitor.NewRequireStatementVisitor(v.visitorCtx).VisitRequireStatement(ctx.RequireStatement().(*pmlantlr.RequireStatementContext))
	default:
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, "unsupported basic statement")
	}
}

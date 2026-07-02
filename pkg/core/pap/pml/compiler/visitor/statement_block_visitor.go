package visitor

import (
	"fmt"

	antlr4 "github.com/antlr4-go/antlr/v4"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	operationvisitor "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	pmltype "github.com/jtejido/ngac/pkg/core/pap/pml/type"
)

type StatementBlockVisitor struct {
	PMLBaseVisitor
	returnType    typepkg.Type
	allowQueryOps bool
}

type StatementBlockResult struct {
	allPathsReturned bool
	stmts            statement.PMLStatementBlock
}

func NewStatementBlockVisitor(visitorCtx *pmlcontext.VisitorContext, returnType typepkg.Type, allowQueryOps bool) StatementBlockVisitor {
	return StatementBlockVisitor{
		PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx),
		returnType:     returnType,
		allowQueryOps:  allowQueryOps,
	}
}

func (r StatementBlockResult) AllPathsReturned() bool {
	return r.allPathsReturned
}

func (r StatementBlockResult) Statements() statement.PMLStatementBlock {
	return r.stmts
}

func (v StatementBlockVisitor) VisitBasicStatementBlock(ctx *pmlantlr.BasicStatementBlockContext) (StatementBlockResult, error) {
	localCtx := v.visitorCtx.CopyFunctionsOnly()
	if v.allowQueryOps {
		localCtx = v.visitorCtx.CopyFunctionsAndQueriesOnly()
	}
	stmts, stmtErrs := compileBasicStatements(localCtx, ctx.AllBasicStatement())
	if len(stmtErrs) > 0 {
		return StatementBlockResult{}, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(stmtErrs)
	}
	allPathsReturned, err := CheckAllPathsReturned(stmts, v.returnType)
	if err != nil {
		return StatementBlockResult{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
	}
	return StatementBlockResult{allPathsReturned: allPathsReturned, stmts: statement.NewPMLStatementBlockFromSlice(stmts)}, nil
}

func (v StatementBlockVisitor) VisitOnPatternBlock(ctx *pmlantlr.OnPatternBlockContext) (StatementBlockResult, error) {
	localCtx := v.visitorCtx.CopyFunctionsAndQueriesOnly()
	stmts, stmtErrs := compileBasicStatements(localCtx, ctx.AllBasicStatement())
	if len(stmtErrs) > 0 {
		return StatementBlockResult{}, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(stmtErrs)
	}
	allPathsReturned, err := CheckAllPathsReturned(stmts, v.returnType)
	if err != nil {
		return StatementBlockResult{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
	}
	return StatementBlockResult{allPathsReturned: allPathsReturned, stmts: statement.NewPMLStatementBlockFromSlice(stmts)}, nil
}

func (v StatementBlockVisitor) VisitStatementBlock(ctx *pmlantlr.StatementBlockContext) (StatementBlockResult, error) {
	stmts, errs := compileStatementBlock(v.visitorCtx, ctx)
	if len(errs) > 0 {
		return StatementBlockResult{}, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(errs)
	}
	allPathsReturned, err := CheckAllPathsReturned(stmts, v.returnType)
	if err != nil {
		return StatementBlockResult{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx, err.Error())
	}
	return StatementBlockResult{allPathsReturned: allPathsReturned, stmts: statement.NewPMLStatementBlockFromSlice(stmts)}, nil
}

func compileStatementBlock(visitorCtx *pmlcontext.VisitorContext, ctx pmlantlr.IStatementBlockContext) ([]statement.PMLStatement, []compilererror.CompileError) {
	statementCtx := ctx.(*pmlantlr.StatementBlockContext)
	predeclareStatementOperations(visitorCtx, statementCtx.AllStatement())
	stmts := make([]statement.PMLStatement, 0, len(statementCtx.AllStatement()))
	var errs []compilererror.CompileError
	statementVisitor := NewStatementVisitor(visitorCtx)
	for _, stmtCtx := range statementCtx.AllStatement() {
		stmt, err := statementVisitor.VisitStatement(stmtCtx.(*pmlantlr.StatementContext))
		if err != nil {
			if compileErr, ok := err.(*pmlexception.PMLCompilationRuntimeException); ok {
				errs = append(errs, compileErr.Errors()...)
			} else {
				errs = append(errs, compilererror.FromParserRuleContext(stmtCtx.(antlr4.ParserRuleContext), err.Error()))
			}
			continue
		}
		stmts = append(stmts, stmt)
	}
	return stmts, errs
}

func compileBasicStatements(visitorCtx *pmlcontext.VisitorContext, ctxs []pmlantlr.IBasicStatementContext) ([]statement.PMLStatement, []compilererror.CompileError) {
	predeclareBasicOperations(visitorCtx, ctxs)
	stmts := make([]statement.PMLStatement, 0, len(ctxs))
	var errs []compilererror.CompileError
	statementVisitor := NewStatementVisitor(visitorCtx)
	for _, stmtCtx := range ctxs {
		stmt, err := statementVisitor.VisitBasicStatement(stmtCtx.(*pmlantlr.BasicStatementContext))
		if err != nil {
			if compileErr, ok := err.(*pmlexception.PMLCompilationRuntimeException); ok {
				errs = append(errs, compileErr.Errors()...)
			} else {
				errs = append(errs, compilererror.FromParserRuleContext(stmtCtx.(antlr4.ParserRuleContext), err.Error()))
			}
			continue
		}
		stmts = append(stmts, stmt)
	}
	return stmts, errs
}

func predeclareStatementOperations(visitorCtx *pmlcontext.VisitorContext, ctxs []pmlantlr.IStatementContext) {
	signatureVisitor := operationvisitor.NewOperationSignatureVisitor(visitorCtx, true)
	for _, stmtCtx := range ctxs {
		statementCtx := stmtCtx.(*pmlantlr.StatementContext)
		if basicCtx := statementCtx.BasicStatement(); basicCtx != nil {
			predeclareBasicOperations(visitorCtx, []pmlantlr.IBasicStatementContext{basicCtx.(*pmlantlr.BasicStatementContext)})
		}
		adminCtx := statementCtx.AdminOperationStatement()
		if adminCtx == nil {
			continue
		}
		predeclareAdminOperationSignature(signatureVisitor, adminCtx.(*pmlantlr.AdminOperationStatementContext))
	}
}

func predeclareBasicOperations(visitorCtx *pmlcontext.VisitorContext, ctxs []pmlantlr.IBasicStatementContext) {
	signatureVisitor := operationvisitor.NewOperationSignatureVisitor(visitorCtx, true)
	for _, stmtCtx := range ctxs {
		basicCtx := stmtCtx.(*pmlantlr.BasicStatementContext)
		if basicCtx.FunctionDefinitionStatement() == nil {
			continue
		}
		_, _ = signatureVisitor.VisitFunctionSignature(basicCtx.FunctionDefinitionStatement().(*pmlantlr.FunctionDefinitionStatementContext).FunctionSignature().(*pmlantlr.FunctionSignatureContext))
	}
}

func predeclareAdminOperationSignature(signatureVisitor operationvisitor.OperationSignatureVisitor, ctx *pmlantlr.AdminOperationStatementContext) {
	switch {
	case ctx.AdminOpDefinitionStatement() != nil:
		_, _ = signatureVisitor.VisitAdminOpSignature(ctx.AdminOpDefinitionStatement().(*pmlantlr.AdminOpDefinitionStatementContext).AdminOpSignature().(*pmlantlr.AdminOpSignatureContext))
	case ctx.ResourceOpDefinitionStatement() != nil:
		_, _ = signatureVisitor.VisitResourceOpSignature(ctx.ResourceOpDefinitionStatement().(*pmlantlr.ResourceOpDefinitionStatementContext).ResourceOpSignature().(*pmlantlr.ResourceOpSignatureContext))
	case ctx.RoutineDefinitionStatement() != nil:
		_, _ = signatureVisitor.VisitRoutineSignature(ctx.RoutineDefinitionStatement().(*pmlantlr.RoutineDefinitionStatementContext).RoutineSignature().(*pmlantlr.RoutineSignatureContext))
	case ctx.QueryOpDefinitionStatement() != nil:
		_, _ = signatureVisitor.VisitQueryOpSignature(ctx.QueryOpDefinitionStatement().(*pmlantlr.QueryOpDefinitionStatementContext).QueryOpSignature().(*pmlantlr.QueryOpSignatureContext))
	}
}

func CheckAllPathsReturned(statements []statement.PMLStatement, returnType typepkg.Type) (bool, error) {
	if len(statements) == 0 {
		return false, nil
	}

	lastStmt := statements[len(statements)-1]
	if returnStmt, ok := asReturnStatement(lastStmt); ok {
		if !returnStmt.MatchesReturnType(returnType) {
			return false, fmt.Errorf("return statement %q does not match return type %s", returnStmt.String(), pmltype.ToPMLString(returnType))
		}
		return true, nil
	}

	allPathsReturned := false
	for i, stmt := range statements {
		if typed, ok := asReturnStatement(stmt); ok {
			if i < len(statements)-1 {
				return false, fmt.Errorf("return should be last statement in block")
			}
			if !typed.MatchesReturnType(returnType) {
				return false, fmt.Errorf("return statement %q does not match return type %s", typed.String(), pmltype.ToPMLString(returnType))
			}
			return true, nil
		}
		switch typed := stmt.(type) {
		case basic.IfStatement:
			check, err := allIfStatementPathsReturned(typed, returnType)
			if err != nil {
				return false, err
			}
			if !check {
				return false, nil
			}
			allPathsReturned = true
		}
	}

	return allPathsReturned, nil
}

func asReturnStatement(stmt statement.PMLStatement) (*basic.ReturnStatement, bool) {
	switch typed := stmt.(type) {
	case basic.ReturnStatement:
		return &typed, true
	case *basic.ReturnStatement:
		return typed, true
	default:
		return nil, false
	}
}

func allIfStatementPathsReturned(ifStmt basic.IfStatement, returnType typepkg.Type) (bool, error) {
	check, err := CheckAllPathsReturned(ifStmt.IfBlock().Block().Statements(), returnType)
	if err != nil || !check {
		return check, err
	}
	for _, conditionalBlock := range ifStmt.ElseIfBlocks() {
		check, err = CheckAllPathsReturned(conditionalBlock.Block().Statements(), returnType)
		if err != nil || !check {
			return check, err
		}
	}
	return CheckAllPathsReturned(ifStmt.ElseBlock().Statements(), returnType)
}

package visitor

import (
	"slices"

	obevent "github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	obeventop "github.com/jtejido/ngac/pkg/core/pap/obligation/event/operation"
	obeventsubject "github.com/jtejido/ngac/pkg/core/pap/obligation/event/subject"
	obresponse "github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	"github.com/jtejido/ngac/pkg/core/pap/pml/compiler"
	compilererror "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/error"
	operationvisitor "github.com/jtejido/ngac/pkg/core/pap/pml/compiler/visitor/operation"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	literalexpr "github.com/jtejido/ngac/pkg/core/pap/pml/expression/literal"
	pmloperation "github.com/jtejido/ngac/pkg/core/pap/pml/operation"
	pmlroutine "github.com/jtejido/ngac/pkg/core/pap/pml/operation/routine"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/basic"
	statementoperation "github.com/jtejido/ngac/pkg/core/pap/pml/statement/operation"
)

type CreateObligationStmtVisitor struct {
	PMLBaseVisitor
}

func NewCreateObligationStmtVisitor(visitorCtx *pmlcontext.VisitorContext) CreateObligationStmtVisitor {
	return CreateObligationStmtVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v CreateObligationStmtVisitor) VisitCreateObligationStatement(ctx *pmlantlr.CreateObligationStatementContext) (statementoperation.CreateObligationStatement, error) {
	nameExpr, err := CompileExpressionExpected(v.visitorCtx, ctx.GetName(), typepkg.STRING_TYPE)
	if err != nil {
		return statementoperation.CreateObligationStatement{}, err
	}

	eventPattern, err := newObligationEventPatternVisitor(v.visitorCtx).VisitEventPattern(ctx.EventPattern().(*pmlantlr.EventPatternContext))
	if err != nil {
		return statementoperation.CreateObligationStatement{}, err
	}

	response, err := newObligationResponseVisitor(v.visitorCtx).VisitResponse(ctx.Response().(*pmlantlr.ResponseContext))
	if err != nil {
		return statementoperation.CreateObligationStatement{}, err
	}

	return statementoperation.NewCreateObligationStatement(nameExpr, eventPattern, response), nil
}

type obligationEventPatternVisitor struct {
	PMLBaseVisitor
}

func newObligationEventPatternVisitor(visitorCtx *pmlcontext.VisitorContext) obligationEventPatternVisitor {
	return obligationEventPatternVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v obligationEventPatternVisitor) VisitEventPattern(ctx *pmlantlr.EventPatternContext) (obevent.EventPattern, error) {
	subjectPattern, err := newObligationSubjectPatternVisitor(v.visitorCtx).VisitSubjectPattern(ctx.SubjectPattern())
	if err != nil {
		return obevent.EventPattern{}, err
	}
	operationPattern, err := newObligationOperationPatternVisitor(v.visitorCtx).VisitOperationPattern(ctx.OperationPattern())
	if err != nil {
		return obevent.EventPattern{}, err
	}
	return obevent.NewEventPattern(subjectPattern, operationPattern), nil
}

type obligationSubjectPatternVisitor struct {
	PMLBaseVisitor
}

func newObligationSubjectPatternVisitor(visitorCtx *pmlcontext.VisitorContext) obligationSubjectPatternVisitor {
	return obligationSubjectPatternVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v obligationSubjectPatternVisitor) VisitSubjectPattern(ctx pmlantlr.ISubjectPatternContext) (obeventsubject.SubjectPattern, error) {
	switch typed := ctx.(type) {
	case *pmlantlr.AnyUserPatternContext:
		return obeventsubject.NewAnySubjectPattern(), nil
	case *pmlantlr.UserPatternContext:
		expr, err := newObligationSubjectPatternExpressionVisitor(v.visitorCtx).VisitSubjectPatternExpression(typed.SubjectPatternExpression())
		if err != nil {
			return obeventsubject.SubjectPattern{}, err
		}
		return obeventsubject.NewSubjectPattern(expr), nil
	default:
		return obeventsubject.SubjectPattern{}, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx.(*pmlantlr.SubjectPatternContext), "unsupported subject pattern")
	}
}

type obligationSubjectPatternExpressionVisitor struct {
	PMLBaseVisitor
}

func newObligationSubjectPatternExpressionVisitor(visitorCtx *pmlcontext.VisitorContext) obligationSubjectPatternExpressionVisitor {
	return obligationSubjectPatternExpressionVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v obligationSubjectPatternExpressionVisitor) VisitSubjectPatternExpression(ctx pmlantlr.ISubjectPatternExpressionContext) (any, error) {
	switch typed := ctx.(type) {
	case *pmlantlr.NegateSubjectPatternExpressionContext:
		expr, err := v.VisitSubjectPatternExpression(typed.SubjectPatternExpression())
		if err != nil {
			return nil, err
		}
		return obeventsubject.NewNegateSubjectPatternExpression(expr), nil
	case *pmlantlr.ParenSubjectPatternExpressionContext:
		expr, err := v.VisitSubjectPatternExpression(typed.SubjectPatternExpression())
		if err != nil {
			return nil, err
		}
		return obeventsubject.NewParenSubjectPatternExpression(expr), nil
	case *pmlantlr.LogicalSubjectPatternExpressionContext:
		left, err := v.VisitSubjectPatternExpression(typed.GetLeft())
		if err != nil {
			return nil, err
		}
		right, err := v.VisitSubjectPatternExpression(typed.GetRight())
		if err != nil {
			return nil, err
		}
		return obeventsubject.NewLogicalSubjectPatternExpression(left, right, typed.LOGICAL_AND() != nil), nil
	case *pmlantlr.UsernameSubjectContext:
		expr, err := CompileExpressionExpected(v.visitorCtx, typed.Expression(), typepkg.STRING_TYPE)
		if err != nil {
			return nil, err
		}
		return obeventsubject.NewUsernamePatternExpression(expr), nil
	case *pmlantlr.ProcessSubjectContext:
		expr, err := CompileExpressionExpected(v.visitorCtx, typed.Expression(), typepkg.STRING_TYPE)
		if err != nil {
			return nil, err
		}
		return obeventsubject.NewProcessSubjectPatternExpression(expr), nil
	case *pmlantlr.InSubjectContext:
		expr, err := CompileExpressionExpected(v.visitorCtx, typed.Expression(), typepkg.STRING_TYPE)
		if err != nil {
			return nil, err
		}
		return obeventsubject.NewInSubjectPatternExpression(expr), nil
	default:
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx.(*pmlantlr.SubjectPatternExpressionContext), "unsupported subject pattern expression")
	}
}

type obligationOperationPatternVisitor struct {
	PMLBaseVisitor
}

func newObligationOperationPatternVisitor(visitorCtx *pmlcontext.VisitorContext) obligationOperationPatternVisitor {
	return obligationOperationPatternVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v obligationOperationPatternVisitor) VisitOperationPattern(ctx pmlantlr.IOperationPatternContext) (any, error) {
	switch typed := ctx.(type) {
	case *pmlantlr.AnyOperationContext:
		return obeventop.NewAnyOperationPattern(), nil
	case *pmlantlr.OperationPatternFuncContext:
		opName := removeQuotes(typed.GetOpName().(*pmlantlr.StringLitContext))
		if typed.OnPattern() == nil {
			return obeventop.NewMatchesOperationPattern(opName), nil
		}
		return v.visitOperationPatternFunc(opName, typed.OnPattern().(*pmlantlr.OnPatternContext))
	default:
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(ctx.(*pmlantlr.OperationPatternContext), "unsupported operation pattern")
	}
}

func (v obligationOperationPatternVisitor) visitOperationPatternFunc(opName string, onCtx *pmlantlr.OnPatternContext) (any, error) {
	op, err := v.visitorCtx.Scope().GetOperation(opName)
	if err != nil {
		return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(onCtx, err.Error())
	}

	argNames := []string{}
	if onCtx.ArgNames() != nil {
		for _, id := range onCtx.ArgNames().(*pmlantlr.ArgNamesContext).AllID() {
			argNames = append(argNames, id.GetText())
		}
	}

	patternParams := []param.FormalParameter{}
	eventParams := op.EventParameters()
	eventParamNames := make([]string, 0, len(eventParams))
	for _, formal := range eventParams {
		eventParamNames = append(eventParamNames, formal.Name())
	}
	for _, argName := range argNames {
		if !slices.Contains(eventParamNames, argName) {
			return nil, pmlexception.NewPMLCompilationRuntimeExceptionFromContext(onCtx, "expected arg names "+formatStringList(eventParamNames)+" but found "+formatStringList(argNames))
		}
	}
	for _, formal := range eventParams {
		if slices.Contains(argNames, formal.Name()) {
			patternParams = append(patternParams, formal)
		}
	}

	routine := pmlroutine.NewPMLStmtsRoutine("", typepkg.BOOLEAN_TYPE, patternParams, statement.NewPMLStatementBlock(
		basic.NewReturnStatement(literalexpr.NewBoolLiteralExpression(true)),
	))
	if onCtx.OnPatternBlock() != nil {
		stmts, err := operationvisitor.ParseOnStatementBlock(v.visitorCtx.CopyFunctionsAndQueriesOnly(), onCtx.OnPatternBlock().(*pmlantlr.OnPatternBlockContext), typepkg.BOOLEAN_TYPE, patternParams)
		if err != nil {
			return nil, err
		}
		routine = pmlroutine.NewPMLStmtsRoutine("", typepkg.BOOLEAN_TYPE, patternParams, stmts)
	}

	return obeventop.NewMatchesOperationPatternWithOnPattern(opName, obeventop.NewOnPattern(argNames, routine)), nil
}

type obligationResponseVisitor struct {
	PMLBaseVisitor
}

func newObligationResponseVisitor(visitorCtx *pmlcontext.VisitorContext) obligationResponseVisitor {
	return obligationResponseVisitor{PMLBaseVisitor: NewPMLBaseVisitor(visitorCtx)}
}

func (v obligationResponseVisitor) VisitResponse(ctx *pmlantlr.ResponseContext) (obresponse.ObligationResponse, error) {
	eventCtxVar := ctx.ID().GetText()
	localVisitorCtx := v.visitorCtx.Copy()
	if err := localVisitorCtx.Scope().AddVariable(eventCtxVar, compiler.NewVariable(eventCtxVar, typepkg.MapOf(typepkg.STRING_TYPE, typepkg.ANY_TYPE), true)); err != nil {
		v.visitorCtx.ErrorLog().AddError(ctx, err.Error())
	}

	responseBlockCtx := ctx.ResponseBlock().(*pmlantlr.ResponseBlockContext)
	statementVisitor := NewStatementVisitor(localVisitorCtx)
	responseStmts := make([]any, 0, len(responseBlockCtx.AllStatement()))
	var responseErrs []compilererror.CompileError
	for _, stmtCtx := range responseBlockCtx.AllStatement() {
		stmt, err := statementVisitor.VisitStatement(stmtCtx.(*pmlantlr.StatementContext))
		if err != nil {
			if compileErr, ok := err.(*pmlexception.PMLCompilationRuntimeException); ok {
				responseErrs = append(responseErrs, compileErr.Errors()...)
			} else {
				responseErrs = append(responseErrs, compilererror.FromParserRuleContext(stmtCtx, err.Error()))
			}
			continue
		}
		responseStmts = append(responseStmts, stmt)
	}
	if len(responseErrs) > 0 {
		return obresponse.ObligationResponse{}, pmlexception.NewPMLCompilationRuntimeExceptionFromErrors(responseErrs)
	}
	return obresponse.NewObligationResponse(eventCtxVar, responseStmts), nil
}

func formatStringList(items []string) string {
	cloned := append([]string{}, items...)
	slices.Sort(cloned)
	out := "["
	for i, item := range cloned {
		if i > 0 {
			out += " "
		}
		out += item
	}
	out += "]"
	return out
}

var (
	_ = compilererror.CompileError{}
	_ = pmloperation.PMLOperationSignature{}
)

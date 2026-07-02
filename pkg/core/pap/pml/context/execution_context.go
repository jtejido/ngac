package context

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/pml/scope"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type ExecutionContext struct {
	author           policyctx.UserContext
	scope            scope.Scope[any, operation.Op]
	pap              pap.Runtime
	statementRuntime pap.Runtime
	operationRuntime pap.Runtime
}

func NewExecutionContext(author policyctx.UserContext, p pap.Runtime) (*ExecutionContext, error) {
	execScope, err := scope.NewExecuteScope(p)
	if err != nil {
		return nil, err
	}
	return &ExecutionContext{author: author, scope: execScope, pap: p}, nil
}

func NewExecutionContextWithScope(author policyctx.UserContext, p pap.Runtime, s scope.Scope[any, operation.Op]) *ExecutionContext {
	return &ExecutionContext{author: author, scope: s, pap: p}
}

func (c *ExecutionContext) Author() policyctx.UserContext {
	return c.author
}

func (c *ExecutionContext) Scope() scope.Scope[any, operation.Op] {
	return c.scope
}

func (c *ExecutionContext) PAP() pap.Runtime {
	return c.pap
}

func (c *ExecutionContext) SetStatementRuntime(runtime pap.Runtime) {
	c.statementRuntime = runtime
}

func (c *ExecutionContext) SetOperationRuntime(runtime pap.Runtime) {
	c.operationRuntime = runtime
}

func (c *ExecutionContext) Copy() (*ExecutionContext, error) {
	copyCtx := NewExecutionContextWithScope(c.author, c.pap, c.scope.Copy())
	copyCtx.statementRuntime = c.statementRuntime
	copyCtx.operationRuntime = c.operationRuntime
	return copyCtx, nil
}

func (c *ExecutionContext) CopyWithParentScope() (*ExecutionContext, error) {
	if c.scope.ParentScope() == nil {
		copiedScope := c.scope.Copy()
		copiedScope.SetVariables(map[string]any{})
		copyCtx := NewExecutionContextWithScope(c.author, c.pap, copiedScope)
		copyCtx.statementRuntime = c.statementRuntime
		copyCtx.operationRuntime = c.operationRuntime
		return copyCtx, nil
	}
	copyCtx := NewExecutionContextWithScope(c.author, c.pap, c.scope.ParentScope().Copy())
	copyCtx.statementRuntime = c.statementRuntime
	copyCtx.operationRuntime = c.operationRuntime
	return copyCtx, nil
}

func (c *ExecutionContext) WriteArgsToScope(args arg.Args) (*ExecutionContext, error) {
	copyCtx, err := c.Copy()
	if err != nil {
		return nil, err
	}
	args.ForEach(func(formalArg param.FormalParameter, value any) {
		copyCtx.scope.UpdateVariable(formalArg.Name(), value)
	})
	return copyCtx, nil
}

func (c *ExecutionContext) ExecuteStatements(stmts []statement.PMLStatement, args arg.Args) (result.StatementResult, error) {
	copyCtx, err := c.WriteArgsToScope(args)
	if err != nil {
		return nil, err
	}
	if err := predeclareOperationDefinitions(copyCtx, stmts); err != nil {
		return nil, err
	}
	runtime := c.pap
	if c.statementRuntime != nil {
		runtime = c.statementRuntime
	}
	copyCtx.pap = runtime

	for _, stmt := range stmts {
		execResult, err := stmt.Execute(copyCtx, runtime)
		if err != nil {
			return nil, err
		}

		c.scope.OverwriteFromScope(copyCtx.scope)

		switch typed := execResult.(type) {
		case result.ReturnResult:
			return typed, nil
		case result.BreakResult:
			return typed, nil
		case result.ContinueResult:
			return typed, nil
		}
	}

	return result.VoidResult{}, nil
}

func (c *ExecutionContext) ExecuteOperationStatements(stmts []statement.PMLStatement, args arg.Args) (any, error) {
	if c.operationRuntime != nil {
		copyCtx, err := c.WriteArgsToScope(args)
		if err != nil {
			return nil, err
		}
		plainCtx := NewExecutionContextWithScope(copyCtx.author, c.operationRuntime, copyCtx.scope)
		return plainCtx.ExecuteOperationStatements(stmts, arg.NewArgs())
	}
	stmtResult, err := c.ExecuteStatements(stmts, args)
	if err != nil {
		return nil, err
	}
	if ret, ok := stmtResult.(result.ReturnResult); ok {
		return ret.Value(), nil
	}
	return nil, nil
}

func (c *ExecutionContext) ExecuteRoutineStatements(stmts []statement.PMLStatement, args arg.Args) (any, error) {
	stmtResult, err := c.ExecuteStatements(stmts, args)
	if err != nil {
		return nil, err
	}
	if ret, ok := stmtResult.(result.ReturnResult); ok {
		return ret.Value(), nil
	}
	return nil, nil
}

func predeclareOperationDefinitions(ctx *ExecutionContext, stmts []statement.PMLStatement) error {
	type operationDefinitionCarrier interface {
		GetOperation() operation.Op
	}

	for _, stmt := range stmts {
		_, ok := stmt.(statement.OperationDefinitionStatement)
		if !ok {
			continue
		}
		opCarrier, ok := stmt.(operationDefinitionCarrier)
		if !ok {
			continue
		}
		op := opCarrier.GetOperation()
		if ctx.Scope().OperationExists(op.GetName()) {
			continue
		}
		if err := ctx.Scope().AddOperation(op.GetName(), op); err != nil {
			return err
		}
	}
	return nil
}

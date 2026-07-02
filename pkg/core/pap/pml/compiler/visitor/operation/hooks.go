package operation

import (
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlantlr "github.com/jtejido/ngac/pkg/core/pap/pml/antlr"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

var (
	CompileExpressionExpectedHook func(*pmlcontext.VisitorContext, pmlantlr.IExpressionContext, typepkg.Type) (expression.Expression, error)
	VisitBasicStatementBlockHook  func(*pmlcontext.VisitorContext, *pmlantlr.BasicStatementBlockContext, typepkg.Type, bool) (statement.PMLStatementBlock, bool, error)
	VisitOnPatternBlockHook       func(*pmlcontext.VisitorContext, *pmlantlr.OnPatternBlockContext, typepkg.Type) (statement.PMLStatementBlock, bool, error)
	VisitStatementBlockHook       func(*pmlcontext.VisitorContext, *pmlantlr.StatementBlockContext, typepkg.Type) (statement.PMLStatementBlock, bool, error)
)

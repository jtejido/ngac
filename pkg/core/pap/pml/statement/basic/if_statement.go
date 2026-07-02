package basic

import (
	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type ConditionalBlock struct {
	condition expression.Expression
	block     statement.PMLStatementBlock
}

func NewConditionalBlock(condition expression.Expression, block statement.PMLStatementBlock) ConditionalBlock {
	return ConditionalBlock{condition: condition, block: block}
}

func (b ConditionalBlock) Condition() expression.Expression {
	return b.condition
}

func (b ConditionalBlock) Block() statement.PMLStatementBlock {
	return b.block
}

type IfStatement struct {
	BasicStatement
	ifBlock             ConditionalBlock
	elseIfBlocks        []ConditionalBlock
	elseBlockStatements statement.PMLStatementBlock
}

func NewIfStatement(ifBlock ConditionalBlock, elseIfBlocks []ConditionalBlock, elseBlock statement.PMLStatementBlock) IfStatement {
	return IfStatement{
		ifBlock:             ifBlock,
		elseIfBlocks:        append([]ConditionalBlock{}, elseIfBlocks...),
		elseBlockStatements: elseBlock,
	}
}

func (s IfStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)
	conditionValue, err := s.ifBlock.condition.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	if conditionValue.(bool) {
		return s.ifBlock.block.Execute(execCtx, papInstance)
	}
	for _, conditionalBlock := range s.elseIfBlocks {
		conditionValue, err = conditionalBlock.condition.Execute(execCtx, papInstance)
		if err != nil {
			return nil, err
		}
		if conditionValue.(bool) {
			return execCtx.ExecuteStatements(conditionalBlock.block.Statements(), arg.NewArgs())
		}
	}
	return s.elseBlockStatements.Execute(execCtx, papInstance)
}

func (s IfStatement) ToFormattedString(indentLevel int) string {
	formatted := statement.Indent(indentLevel) + "if " + s.ifBlock.condition.String() + " " + s.ifBlock.block.ToFormattedString(indentLevel)
	for _, block := range s.elseIfBlocks {
		formatted += " else if " + block.condition.String() + " " + block.block.ToFormattedString(indentLevel)
	}
	if !s.elseBlockStatements.IsEmpty() {
		formatted += " else " + s.elseBlockStatements.ToFormattedString(indentLevel)
	}
	return formatted
}

func (s IfStatement) String() string {
	return s.ToFormattedString(0)
}

func (s IfStatement) StatementResult() result.StatementResult {
	return result.VoidResult{}
}

func (s IfStatement) IfBlock() ConditionalBlock {
	return s.ifBlock
}

func (s IfStatement) ElseIfBlocks() []ConditionalBlock {
	return append([]ConditionalBlock{}, s.elseIfBlocks...)
}

func (s IfStatement) ElseBlock() statement.PMLStatementBlock {
	return s.elseBlockStatements
}

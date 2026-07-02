package operation

import (
	commonnode "github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap"
	coreop "github.com/jtejido/ngac/pkg/core/pap/operation"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	graphop "github.com/jtejido/ngac/pkg/core/pap/operation/graph"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
)

type CreateNonPCStatement struct {
	OperationStatement
	nodeType commonnode.NodeType
	nameExpr expression.Expression
	inExpr   expression.Expression
}

func NewCreateNonPCStatement(nameExpr expression.Expression, nodeType commonnode.NodeType, inExpr expression.Expression) CreateNonPCStatement {
	return CreateNonPCStatement{
		OperationStatement: NewOperationStatement(createNodeOpForType(nodeType)),
		nodeType:           nodeType,
		nameExpr:           nameExpr,
		inExpr:             inExpr,
	}
}

func (s CreateNonPCStatement) Execute(ctx any, papValue any) (any, error) {
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)

	nameValue, err := s.nameExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}
	inValue, err := s.inExpr.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}

	parentNames, err := stringSliceValue(inValue)
	if err != nil {
		return nil, err
	}
	parentIDs, err := resolveNodeIDsByNameList(papInstance, parentNames)
	if err != nil {
		return nil, err
	}

	argsValue := arg.NewArgs().
		PutUnchecked(coreop.NameParam, nameValue).
		PutUnchecked(graphop.CreateNodeDescendantsParam, parentIDs)
	return s.ExecutePrepared(execCtx, papInstance, argsValue)
}

func (s CreateNonPCStatement) ToFormattedString(indentLevel int) string {
	return statement.Indent(indentLevel) + "create " + nodeTypeString(s.nodeType) + " " + s.nameExpr.String() + " in " + s.inExpr.String()
}

func (s CreateNonPCStatement) String() string {
	return s.ToFormattedString(0)
}

func createNodeOpForType(nodeType commonnode.NodeType) coreop.Op {
	switch nodeType {
	case commonnode.OA:
		op := graphop.NewCreateObjectAttributeOp()
		return op
	case commonnode.O:
		op := graphop.NewCreateObjectOp()
		return op
	case commonnode.UA:
		op := graphop.NewCreateUserAttributeOp()
		return op
	default:
		op := graphop.NewCreateUserOp()
		return op
	}
}

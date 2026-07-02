package basic

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/arg"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	"github.com/jtejido/ngac/pkg/core/pap/pml/statement/result"
)

type ForeachStatement struct {
	BasicStatement
	varName      string
	valueVarName string
	iter         expression.Expression
	statements   []statement.PMLStatement
}

func NewForeachStatement(varName, valueVarName string, iter expression.Expression, stmts []statement.PMLStatement) ForeachStatement {
	return ForeachStatement{
		varName:      varName,
		valueVarName: valueVarName,
		iter:         iter,
		statements:   append([]statement.PMLStatement{}, stmts...),
	}
}

func (s ForeachStatement) Execute(ctx any, papValue any) (any, error) {
	if len(s.statements) == 0 {
		return result.VoidResult{}, nil
	}
	execCtx := ctx.(*pmlcontext.ExecutionContext)
	papInstance := papValue.(pap.Runtime)
	iterValue, err := s.iter.Execute(execCtx, papInstance)
	if err != nil {
		return nil, err
	}

	switch iterType := s.iter.Type().(type) {
	case typepkg.ListType:
		listValue := reflect.ValueOf(iterValue)
		if !listValue.IsValid() || (listValue.Kind() != reflect.Slice && listValue.Kind() != reflect.Array) {
			return result.VoidResult{}, nil
		}
		for i := 0; i < listValue.Len(); i++ {
			item := listValue.Index(i).Interface()
			argsValue := arg.NewArgs().PutUnchecked(param.NewFormalParameter(s.varName, iterType.ElementType()), item)
			stmtResult, err := execCtx.ExecuteStatements(s.statements, argsValue)
			if err != nil {
				return nil, err
			}
			switch stmtResult.(type) {
			case result.BreakResult:
				return result.VoidResult{}, nil
			case result.ReturnResult:
				return stmtResult, nil
			}
		}
	case typepkg.MapType:
		mapValue := reflect.ValueOf(iterValue)
		if mapValue.Kind() != reflect.Map {
			return result.VoidResult{}, nil
		}
		keys := mapValue.MapKeys()
		slices.SortFunc(keys, func(a, b reflect.Value) int {
			return compareForeachMapKeys(a.Interface(), b.Interface())
		})
		for _, key := range keys {
			argsValue := arg.NewArgs().PutUnchecked(param.NewFormalParameter(s.varName, typepkg.ResolveTypeOfObject(key.Interface())), key.Interface())
			if s.valueVarName != "" {
				argsValue = argsValue.PutUnchecked(param.NewFormalParameter(s.valueVarName, iterType.ValueType()), mapValue.MapIndex(key).Interface())
			}
			stmtResult, err := execCtx.ExecuteStatements(s.statements, argsValue)
			if err != nil {
				return nil, err
			}
			switch stmtResult.(type) {
			case result.BreakResult:
				return result.VoidResult{}, nil
			case result.ReturnResult:
				return stmtResult, nil
			}
		}
	}

	return result.VoidResult{}, nil
}

func (s ForeachStatement) ToFormattedString(indentLevel int) string {
	namePart := s.varName
	if s.valueVarName != "" {
		namePart = fmt.Sprintf("%s, %s", s.varName, s.valueVarName)
	}
	return statement.Indent(indentLevel) + "foreach " + namePart + " in " + s.iter.String() + " " + statement.NewPMLStatementBlockFromSlice(s.statements).ToFormattedString(indentLevel)
}

func (s ForeachStatement) String() string {
	return s.ToFormattedString(0)
}

func compareForeachMapKeys(a, b any) int {
	return compareForeachKeyString(fmt.Sprint(a), fmt.Sprint(b))
}

func compareForeachKeyString(a, b string) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

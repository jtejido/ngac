package literal

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/jtejido/ngac/pkg/core/pap"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	pmlcontext "github.com/jtejido/ngac/pkg/core/pap/pml/context"
	"github.com/jtejido/ngac/pkg/core/pap/pml/expression"
)

type MapLiteralEntry struct {
	key   expression.Expression
	value expression.Expression
}

func NewMapLiteralEntry(key, value expression.Expression) MapLiteralEntry {
	return MapLiteralEntry{key: key, value: value}
}

func (e MapLiteralEntry) Key() expression.Expression   { return e.key }
func (e MapLiteralEntry) Value() expression.Expression { return e.value }

type MapLiteralExpression struct {
	entries   []MapLiteralEntry
	keyType   typepkg.Type
	valueType typepkg.Type
}

func NewMapLiteralExpression(compiledExpressions map[expression.Expression]expression.Expression, keyType, valueType typepkg.Type) MapLiteralExpression {
	entries := make([]MapLiteralEntry, 0, len(compiledExpressions))
	for k, v := range compiledExpressions {
		entries = append(entries, NewMapLiteralEntry(k, v))
	}
	slices.SortFunc(entries, func(a, b MapLiteralEntry) int {
		return strings.Compare(a.Key().String(), b.Key().String())
	})
	return NewMapLiteralExpressionFromEntries(entries, keyType, valueType)
}

func NewMapLiteralExpressionFromEntries(entries []MapLiteralEntry, keyType, valueType typepkg.Type) MapLiteralExpression {
	cloned := make([]MapLiteralEntry, len(entries))
	copy(cloned, entries)
	return MapLiteralExpression{entries: cloned, keyType: keyType, valueType: valueType}
}

func (e MapLiteralExpression) Entries() []MapLiteralEntry {
	out := make([]MapLiteralEntry, len(e.entries))
	copy(out, e.entries)
	return out
}

func (e MapLiteralExpression) Type() typepkg.Type {
	return typepkg.MapOf(e.keyType, e.valueType)
}

func (e MapLiteralExpression) Execute(ctx *pmlcontext.ExecutionContext, pap pap.Runtime) (any, error) {
	generic := map[any]any{}
	for _, entry := range e.entries {
		rawKey, err := entry.Key().Execute(ctx, pap)
		if err != nil {
			return nil, err
		}
		rawValue, err := entry.Value().Execute(ctx, pap)
		if err != nil {
			return nil, err
		}
		key, err := e.keyType.Cast(rawKey)
		if err != nil {
			return nil, err
		}
		value, err := e.valueType.Cast(rawValue)
		if err != nil {
			return nil, err
		}
		if !reflect.TypeOf(key).Comparable() {
			return nil, fmt.Errorf("map literal key type %T is not comparable in Go runtime", key)
		}
		generic[key] = value
	}
	if e.keyType.Name() == typepkg.STRING_TYPE.Name() {
		switch e.valueType.Name() {
		case typepkg.STRING_TYPE.Name():
			out := map[string]string{}
			for k, v := range generic {
				out[k.(string)] = v.(string)
			}
			return out, nil
		case typepkg.ANY_TYPE.Name():
			out := map[string]any{}
			for k, v := range generic {
				out[k.(string)] = v
			}
			return out, nil
		}
	}
	return generic, nil
}

func (e MapLiteralExpression) ToFormattedString(_ int) string {
	parts := make([]string, 0, len(e.entries))
	for _, entry := range e.entries {
		parts = append(parts, fmt.Sprintf("%s: %s", entry.Key().String(), entry.Value().String()))
	}
	slices.Sort(parts)
	return fmt.Sprintf("{%s}", strings.Join(parts, ", "))
}

func (e MapLiteralExpression) String() string { return e.ToFormattedString(0) }

func (e MapLiteralExpression) AsType(targetType typepkg.Type) (expression.Expression, error) {
	return expression.AsType(e, targetType)
}

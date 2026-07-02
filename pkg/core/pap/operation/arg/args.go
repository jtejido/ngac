package arg

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
)

type Args struct {
	m map[param.FormalParameter]any
}

func NewArgs() Args {
	return Args{m: map[param.FormalParameter]any{}}
}

func NewArgsFromMap(m map[param.FormalParameter]any) Args {
	if m == nil {
		m = map[param.FormalParameter]any{}
	}
	return Args{m: m}
}

func (a Args) Get(p param.FormalParameter) (any, error) {
	v, ok := a.m[p]
	if !ok {
		return nil, fmt.Errorf("missing argument %s", p.Name())
	}
	return p.ToExpectedType(v)
}

func (a Args) PutUnchecked(p param.FormalParameter, value any) Args {
	a.m[p] = value
	return a
}

func (a Args) Put(p param.FormalParameter, value any) (Args, error) {
	cast, err := p.ToExpectedType(value)
	if err != nil {
		return a, err
	}
	a.m[p] = cast
	return a, nil
}

func (a Args) ForEach(consumer func(param.FormalParameter, any)) {
	for k, v := range a.m {
		consumer(k, v)
	}
}

func (a Args) Map() map[param.FormalParameter]any {
	return a.m
}

func (a Args) ToMap() map[string]any {
	out := make(map[string]any, len(a.m))
	for k, v := range a.m {
		out[k.Name()] = v
	}
	return out
}

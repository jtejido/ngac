package artifact

import (
	"fmt"
	"sync"
)

type Codec[T any] interface {
	Format() string
	Encode(T) (string, error)
	Decode(string) (T, error)
}

type UnsupportedCodec[T any] struct {
	kind string
}

func NewUnsupportedCodec[T any](kind string) UnsupportedCodec[T] {
	return UnsupportedCodec[T]{kind: kind}
}

func (c UnsupportedCodec[T]) Format() string {
	return "unsupported"
}

func (c UnsupportedCodec[T]) Encode(_ T) (string, error) {
	var zero string
	return zero, fmt.Errorf("%s artifact codec is not configured", c.kind)
}

func (c UnsupportedCodec[T]) Decode(_ string) (T, error) {
	var zero T
	return zero, fmt.Errorf("%s artifact codec is not configured", c.kind)
}

type RuntimeRegistryCodec[T any] struct {
	mu      sync.RWMutex
	kind    string
	prefix  string
	counter uint64
	values  map[string]T
}

func NewRuntimeRegistryCodec[T any](kind string, prefix string) *RuntimeRegistryCodec[T] {
	return &RuntimeRegistryCodec[T]{
		kind:   kind,
		prefix: prefix,
		values: map[string]T{},
	}
}

func (c *RuntimeRegistryCodec[T]) Format() string {
	return "runtime-registry"
}

func (c *RuntimeRegistryCodec[T]) Encode(value T) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.counter++
	key := fmt.Sprintf("%s:%d", c.prefix, c.counter)
	c.values[key] = value
	return key, nil
}

func (c *RuntimeRegistryCodec[T]) Decode(key string) (T, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	value, ok := c.values[key]
	if !ok {
		var zero T
		return zero, fmt.Errorf("%s artifact %q not found in runtime registry", c.kind, key)
	}
	return value, nil
}

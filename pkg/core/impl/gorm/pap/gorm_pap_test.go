package pap

import (
	"testing"

	gormstore "github.com/jtejido/ngac/pkg/core/impl/gorm/pap/store"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
)

type stubOperationCodec struct{}

func (stubOperationCodec) Format() string                   { return "stub-op" }
func (stubOperationCodec) Encode(value any) (string, error) { return "", nil }
func (stubOperationCodec) Decode(value string) (any, error) { return nil, nil }

type stubObligationCodec struct{}

func (stubObligationCodec) Format() string { return "stub-obl" }
func (stubObligationCodec) Encode(value obligation.Obligation) (string, error) {
	return "", nil
}
func (stubObligationCodec) Decode(value string) (obligation.Obligation, error) {
	return obligation.Obligation{}, nil
}

func TestWithDefaultStoreOptions(t *testing.T) {
	options := WithDefaultStoreOptions(gormstore.PolicyStoreOptions{})
	if options.OperationCodec == nil {
		t.Fatal("OperationCodec = nil, want default runtime codec")
	}
	if options.ObligationCodec == nil {
		t.Fatal("ObligationCodec = nil, want default runtime codec")
	}
	if got := options.OperationCodec.Format(); got != "runtime-registry" {
		t.Fatalf("OperationCodec.Format() = %q, want runtime-registry", got)
	}
	if got := options.ObligationCodec.Format(); got != "runtime-registry" {
		t.Fatalf("ObligationCodec.Format() = %q, want runtime-registry", got)
	}
}

func TestWithDefaultStoreOptionsPreservesProvidedCodecs(t *testing.T) {
	options := WithDefaultStoreOptions(gormstore.PolicyStoreOptions{
		OperationCodec:  stubOperationCodec{},
		ObligationCodec: stubObligationCodec{},
	})
	if got := options.OperationCodec.Format(); got != "stub-op" {
		t.Fatalf("OperationCodec.Format() = %q, want stub-op", got)
	}
	if got := options.ObligationCodec.Format(); got != "stub-obl" {
		t.Fatalf("ObligationCodec.Format() = %q, want stub-obl", got)
	}
}

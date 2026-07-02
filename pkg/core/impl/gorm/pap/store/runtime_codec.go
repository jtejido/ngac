package store

import (
	"github.com/jtejido/ngac/pkg/core/common/artifact"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
)

type RuntimeOperationCodec = artifact.RuntimeRegistryCodec[any]

func NewRuntimeOperationCodec() *RuntimeOperationCodec {
	return artifact.NewRuntimeRegistryCodec[any]("operation", "op")
}

type RuntimeObligationCodec = artifact.RuntimeRegistryCodec[obligation.Obligation]

func NewRuntimeObligationCodec() *RuntimeObligationCodec {
	return artifact.NewRuntimeRegistryCodec[obligation.Obligation]("obligation", "obl")
}

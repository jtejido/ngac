package store

import "github.com/jtejido/ngac/pkg/core/common/artifact"

type ArtifactCodec[T any] = artifact.Codec[T]
type UnsupportedArtifactCodec[T any] = artifact.UnsupportedCodec[T]

func NewUnsupportedArtifactCodec[T any](kind string) UnsupportedArtifactCodec[T] {
	return artifact.NewUnsupportedCodec[T](kind)
}

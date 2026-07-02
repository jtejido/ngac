package operation

type PMLOperation interface {
	GetSignature() PMLOperationSignature
	SetCtx(ctx any)
	GetCtx() any
}

package statement

type OperationDefinitionStatement interface {
	PMLStatement
	IsOperationDefinitionStatement() bool
}

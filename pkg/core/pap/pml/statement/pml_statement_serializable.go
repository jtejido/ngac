package statement

type PMLStatementSerializable interface {
	ToFormattedString(indentLevel int) string
}

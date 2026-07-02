package json

type JSONObligation struct {
	Name         string              `json:"name"`
	Author       int64               `json:"author"`
	EventPattern JSONEventPattern    `json:"eventPattern"`
	Response     JSONObligationReply `json:"response"`
}

type JSONEventPattern struct {
	SubjectPattern   any `json:"subjectPattern"`
	OperationPattern any `json:"operationPattern"`
}

type JSONObligationReply struct {
	EventContextVariable string `json:"eventContextVariable,omitempty"`
	Statements           []any  `json:"statements,omitempty"`
}

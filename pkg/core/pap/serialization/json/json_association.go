package json

type JSONAssociation struct {
	Target int64    `json:"target"`
	ARSet  []string `json:"arset,omitempty"`
}

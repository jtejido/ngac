package json

type JSONNode struct {
	ID           int64             `json:"id"`
	Name         string            `json:"name"`
	Properties   []JSONProperty    `json:"properties,omitempty"`
	Assignments  []int64           `json:"assignments,omitempty"`
	Associations []JSONAssociation `json:"associations,omitempty"`
}

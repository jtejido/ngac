package json

type JSONProhibition struct {
	Name           string   `json:"name"`
	AccessRightSet []string `json:"accessRightSet,omitempty"`
	InclusionSet   []int64  `json:"inclusionSet,omitempty"`
	ExclusionSet   []int64  `json:"exclusionSet,omitempty"`
	Conjunctive    bool     `json:"conjunctive,omitempty"`
	NodeID         *int64   `json:"nodeId,omitempty"`
	UserID         *int64   `json:"userId,omitempty"`
	Process        string   `json:"process,omitempty"`
}

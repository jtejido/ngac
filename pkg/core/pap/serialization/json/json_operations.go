package json

type JSONOperations struct {
	Admin    []string `json:"admin,omitempty"`
	Resource []string `json:"resource,omitempty"`
	Routine  []string `json:"routine,omitempty"`
	Query    []string `json:"query,omitempty"`
	Function []string `json:"function,omitempty"`
}

func (o *JSONOperations) Empty() bool {
	if o == nil {
		return true
	}
	return len(o.Admin) == 0 &&
		len(o.Resource) == 0 &&
		len(o.Routine) == 0 &&
		len(o.Query) == 0 &&
		len(o.Function) == 0
}

package json

import encodingjson "encoding/json"

type JSONPolicy struct {
	ResourceAccessRights []string          `json:"resourceAccessRights,omitempty"`
	Graph                *JSONGraph        `json:"graph,omitempty"`
	Prohibitions         []JSONProhibition `json:"prohibitions,omitempty"`
	Obligations          []JSONObligation  `json:"obligations,omitempty"`
	Operations           *JSONOperations   `json:"operations,omitempty"`
}

func (p JSONPolicy) String() string {
	data, err := encodingjson.MarshalIndent(p, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(data)
}

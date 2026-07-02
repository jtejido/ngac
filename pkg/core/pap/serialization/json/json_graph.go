package json

type JSONGraph struct {
	PCs     []JSONNode `json:"pcs,omitempty"`
	UAs     []JSONNode `json:"uas,omitempty"`
	OAs     []JSONNode `json:"oas,omitempty"`
	Users   []JSONNode `json:"users,omitempty"`
	Objects []JSONNode `json:"objects,omitempty"`
}

package node

const (
	Wildcard    = "*"
	RepProperty = "rep"
)

var NoProperties = map[string]string{}

type Properties map[string]string

func ToProperties(pairs ...string) map[string]string {
	props := make(map[string]string)
	for i := 0; i < len(pairs)-1; i++ {
		props[pairs[i]] = pairs[i+1]
		i++
	}
	return props
}

func NewProperties(pairs ...string) Properties {
	return Properties(ToProperties(pairs...))
}

func NewPropertiesFromMap(properties map[string]string) Properties {
	cloned := make(map[string]string, len(properties))
	for k, v := range properties {
		cloned[k] = v
	}
	return Properties(cloned)
}

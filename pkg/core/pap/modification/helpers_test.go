package modification_test

import "github.com/jtejido/ngac/pkg/core/pap/operation/accessright"

func equalAccessRightSet(a, b accessright.AccessRightSet) bool {
	if len(a) != len(b) {
		return false
	}
	for ar := range a {
		if !b.Contains(ar) {
			return false
		}
	}
	return true
}

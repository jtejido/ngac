package accessright

import "github.com/jtejido/ngac/pkg/core/common/exception"

func ValidateAccessRights(resourceAccessRights AccessRightSet, accessRightSet []string) error {
	for _, ar := range accessRightSet {
		if !resourceAccessRights.Contains(ar) &&
			!IsAdminAccessRight(ar) &&
			!IsWildcardAccessRight(ar) {
			return exception.NewUnknownAccessRightException(ar)
		}
	}
	return nil
}

func IsAdminAccessRight(ar string) bool {
	return FromString(ar) != nil
}

func IsWildcardAccessRight(ar string) bool {
	return WildcardAccessRightFromString(ar) != nil
}

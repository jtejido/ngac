package exception

import "fmt"

type AdminAccessRightExistsException struct{ *PMException }

func NewAdminAccessRightExistsException(ar string) *AdminAccessRightExistsException {
	return &AdminAccessRightExistsException{PMException: NewPMException(fmt.Sprintf("%s is already defined as an admin access right", ar))}
}

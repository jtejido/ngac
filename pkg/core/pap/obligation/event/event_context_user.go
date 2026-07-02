package event

import "fmt"

type EventContextUser struct {
	Name    string
	Attrs   []string
	Process string
}

func NewEventContextUserWithProcess(name, process string) EventContextUser {
	return EventContextUser{Name: name, Attrs: []string{}, Process: process}
}

func NewEventContextUser(name string) EventContextUser {
	return EventContextUser{Name: name, Attrs: []string{}, Process: ""}
}

func NewEventContextAttrsUser(attrs []string, process string) EventContextUser {
	cloned := append([]string{}, attrs...)
	return EventContextUser{Name: "", Attrs: cloned, Process: process}
}

func NewEventContextAttrsUserNoProcess(attrs []string) EventContextUser {
	return NewEventContextAttrsUser(attrs, "")
}

func (u EventContextUser) IsUser() bool {
	return u.Name != ""
}

func (u EventContextUser) String() string {
	return fmt.Sprintf("EventContextUser{name='%s', attrs=%v, process='%s'}", u.Name, u.Attrs, u.Process)
}

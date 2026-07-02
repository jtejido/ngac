package accessright

type AccessRightSet map[string]struct{}

func New(ops ...string) AccessRightSet {
	s := make(AccessRightSet)
	s.AddAllStrings(ops...)
	return s
}

func NewAdmin(adminAccessRights ...AdminAccessRight) AccessRightSet {
	s := make(AccessRightSet)
	for _, ar := range adminAccessRights {
		s.Add(ar.String())
	}
	return s
}

func NewFromSlice(ops []string) AccessRightSet {
	s := make(AccessRightSet)
	s.AddAllStrings(ops...)
	return s
}

func NewFromSets(a, b AccessRightSet) AccessRightSet {
	s := make(AccessRightSet)
	s.AddAll(a)
	s.AddAll(b)
	return s
}

func AccessRightWildcard() AccessRightSet {
	return New(Wildcard.String())
}

func AdminWildcardAccessRightSet() AccessRightSet {
	return New(AdminWildcard.String())
}

func ResourceWildcardAccessRightSet() AccessRightSet {
	return New(ResourceWildcard.String())
}

func (s AccessRightSet) Add(op string) {
	s[op] = struct{}{}
}

func (s AccessRightSet) AddAll(other AccessRightSet) {
	for op := range other {
		s[op] = struct{}{}
	}
}

func (s AccessRightSet) AddAllStrings(ops ...string) {
	for _, op := range ops {
		s[op] = struct{}{}
	}
}

func (s AccessRightSet) RemoveAll(other AccessRightSet) {
	for op := range other {
		delete(s, op)
	}
}

func (s AccessRightSet) RetainAll(other AccessRightSet) {
	for op := range s {
		if _, ok := other[op]; !ok {
			delete(s, op)
		}
	}
}

func (s AccessRightSet) Contains(op string) bool {
	_, ok := s[op]
	return ok
}

func (s AccessRightSet) ContainsAll(required []string) bool {
	for _, op := range required {
		if !s.Contains(op) {
			return false
		}
	}
	return true
}

func (s AccessRightSet) IsEmpty() bool {
	return len(s) == 0
}

func (s AccessRightSet) Clone() AccessRightSet {
	out := make(AccessRightSet, len(s))
	for op := range s {
		out[op] = struct{}{}
	}
	return out
}

package explain

import (
	"github.com/jtejido/ngac/pkg/core/common/graph/node"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

type ExplainAssociation struct {
	ua        node.Node
	arset     accessright.AccessRightSet
	userPaths []Path
}

func NewExplainAssociation(ua node.Node, arset accessright.AccessRightSet, userPaths []Path) ExplainAssociation {
	paths := make([]Path, len(userPaths))
	copy(paths, userPaths)
	return ExplainAssociation{
		ua:        ua,
		arset:     arset.Clone(),
		userPaths: paths,
	}
}

func (e ExplainAssociation) UA() node.Node { return e.ua }

func (e ExplainAssociation) ARSet() accessright.AccessRightSet { return e.arset.Clone() }

func (e ExplainAssociation) UserPaths() []Path {
	out := make([]Path, len(e.userPaths))
	copy(out, e.userPaths)
	return out
}

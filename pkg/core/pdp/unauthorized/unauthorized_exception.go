package unauthorized

import (
	"fmt"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/query"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
)

type UnauthorizedException struct{ *exception.PMException }

func ForOperation(_ query.GraphQuery, userContext policyctx.UserContext, operation string) *UnauthorizedException {
	return &UnauthorizedException{PMException: exception.NewPMException(fmt.Sprintf("%v cannot perform operation %s", userContext, operation))}
}

func WithMessage(message string) *UnauthorizedException {
	return &UnauthorizedException{PMException: exception.NewPMException(message)}
}

func ForTarget(graphQuery query.GraphQuery, userContext policyctx.UserContext, targetContext policyctx.TargetContext, has accessright.AccessRightSet, required []string) *UnauthorizedException {
	targetStr := targetString(graphQuery, targetContext)
	missing := accessright.New(required...)
	missing.RemoveAll(has)
	if len(required) == 0 {
		return &UnauthorizedException{PMException: exception.NewPMException(fmt.Sprintf("%v does not have any access rights on %s", userContext, targetStr))}
	}
	return &UnauthorizedException{PMException: exception.NewPMException(fmt.Sprintf("%v missing required access rights %v on %s", userContext, missing, targetStr))}
}

func targetString(graphQuery query.GraphQuery, targetContext policyctx.TargetContext) string {
	switch ctx := targetContext.(type) {
	case policyctx.NodeTargetContext:
		name := ctx.Name
		if name == "" {
			if node, err := graphQuery.GetNodeByID(ctx.ID); err == nil && node != nil {
				name = node.Name
			}
		}
		return "{target: " + name + "}"
	case policyctx.AnonymousTargetContext:
		names := make([]string, 0)
		if ctx.AttributeNames != nil {
			for name := range ctx.AttributeNames {
				names = append(names, name)
			}
		} else {
			for id := range ctx.AttributeIDs {
				if node, err := graphQuery.GetNodeByID(id); err == nil && node != nil {
					names = append(names, node.Name)
				}
			}
		}
		return fmt.Sprintf("{target: [%s]}", joinStrings(names))
	default:
		return "{target: unknown}"
	}
}

func joinStrings(names []string) string {
	out := ""
	for i, name := range names {
		if i > 0 {
			out += ", "
		}
		out += name
	}
	return out
}

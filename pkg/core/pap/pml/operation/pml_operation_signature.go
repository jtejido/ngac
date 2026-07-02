package operation

import (
	"fmt"
	"slices"
	"strings"

	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	typepkg "github.com/jtejido/ngac/pkg/core/pap/operation/arg/type"
	"github.com/jtejido/ngac/pkg/core/pap/operation/param"
	"github.com/jtejido/ngac/pkg/core/pap/operation/reqcap"
	pmlstatement "github.com/jtejido/ngac/pkg/core/pap/pml/statement"
	pmltype "github.com/jtejido/ngac/pkg/core/pap/pml/type"
)

type OperationType string

const (
	OperationTypeAdminOp    OperationType = "ADMINOP"
	OperationTypeResourceOp OperationType = "RESOURCEOP"
	OperationTypeQuery      OperationType = "QUERY"
	OperationTypeFunction   OperationType = "FUNCTION"
	OperationTypeRoutine    OperationType = "ROUTINE"
)

type PMLOperationSignature struct {
	typ          OperationType
	name         string
	returnType   typepkg.Type
	formalParams []param.FormalParameter
	eventParams  []param.FormalParameter
	requiredCaps []reqcap.RequiredCapability
}

func NewPMLOperationSignature(typ OperationType, name string, returnType typepkg.Type, formalParams []param.FormalParameter, requiredCaps []reqcap.RequiredCapability) PMLOperationSignature {
	eventParams := append([]param.FormalParameter{}, formalParams...)
	return PMLOperationSignature{
		typ:          typ,
		name:         name,
		returnType:   returnType,
		formalParams: append([]param.FormalParameter{}, formalParams...),
		eventParams:  eventParams,
		requiredCaps: append([]reqcap.RequiredCapability{}, requiredCaps...),
	}
}

func NewPMLOperationSignatureWithEvents(typ OperationType, name string, returnType typepkg.Type, formalParams, eventParams []param.FormalParameter, requiredCaps []reqcap.RequiredCapability) PMLOperationSignature {
	if eventParams == nil {
		eventParams = append([]param.FormalParameter{}, formalParams...)
	}
	return PMLOperationSignature{
		typ:          typ,
		name:         name,
		returnType:   returnType,
		formalParams: append([]param.FormalParameter{}, formalParams...),
		eventParams:  append([]param.FormalParameter{}, eventParams...),
		requiredCaps: append([]reqcap.RequiredCapability{}, requiredCaps...),
	}
}

func (p PMLOperationSignature) Type() OperationType      { return p.typ }
func (p PMLOperationSignature) Name() string             { return p.name }
func (p PMLOperationSignature) ReturnType() typepkg.Type { return p.returnType }
func (p PMLOperationSignature) FormalParameters() []param.FormalParameter {
	return append([]param.FormalParameter{}, p.formalParams...)
}
func (p PMLOperationSignature) EventParameters() []param.FormalParameter {
	return append([]param.FormalParameter{}, p.eventParams...)
}
func (p PMLOperationSignature) RequiredCapabilities() []reqcap.RequiredCapability {
	return append([]reqcap.RequiredCapability{}, p.requiredCaps...)
}

func (p PMLOperationSignature) RequiredFormalParameters() []param.FormalParameter {
	out := make([]param.FormalParameter, 0, len(p.formalParams))
	for _, formal := range p.formalParams {
		if formal.Required() {
			out = append(out, formal)
		}
	}
	return out
}

func (p PMLOperationSignature) ToFormattedString(indentLevel int) string {
	return p.toString(strings.ToLower(string(p.typ)), indentLevel)
}

func (p PMLOperationSignature) toString(prefix string, indentLevel int) string {
	eventArgsStr := p.serializeEventArgs()
	reqCapStr := p.serializeReqCap(indentLevel)
	argsStr := p.serializeFormalArgs()

	indent := pmlstatement.Indent(indentLevel)
	returnType := ""
	if p.returnType != nil && !p.returnType.Equals(typepkg.VOID_TYPE) {
		returnType = pmltype.ToPMLString(p.returnType) + " "
	}

	return fmt.Sprintf("%s%s%s%s %s(%s) %s", eventArgsStr, reqCapStr, indent, prefix, p.name, argsStr, returnType)
}

func (p PMLOperationSignature) serializeEventArgs() string {
	if slices.Equal(p.eventParams, p.formalParams) {
		return ""
	}

	formalParamNames := map[string]struct{}{}
	for _, formal := range p.formalParams {
		formalParamNames[formal.Name()] = struct{}{}
	}

	var b strings.Builder
	b.WriteString("@EventCtx(")
	for i, eventParam := range p.eventParams {
		if i > 0 {
			b.WriteString(", ")
		}
		if _, ok := formalParamNames[eventParam.Name()]; ok {
			b.WriteString(eventParam.Name())
		} else {
			b.WriteString(pmltype.ToPMLString(eventParam.Type()))
			b.WriteByte(' ')
			b.WriteString(eventParam.Name())
		}
	}
	b.WriteString(")\n")
	return b.String()
}

func (p PMLOperationSignature) serializeFormalArgs() string {
	parts := make([]string, 0, len(p.formalParams))
	for _, formal := range p.formalParams {
		annotation := ""
		if formal.IsNode() {
			annotation = "@Node "
		}
		suffix := ""
		if !formal.Required() {
			suffix = "?"
		}
		parts = append(parts, fmt.Sprintf("%s%s %s%s", annotation, pmltype.ToPMLString(formal.Type()), formal.Name(), suffix))
	}
	return strings.Join(parts, ", ")
}

func (p PMLOperationSignature) serializeReqCap(indentLevel int) string {
	reqCapStrs := make([]string, 0, len(p.requiredCaps))
	for _, requiredCap := range p.requiredCaps {
		if formatter, ok := requiredCap.(interface{ ToFormattedString(int) string }); ok {
			reqCapStrs = append(reqCapStrs, formatter.ToFormattedString(indentLevel))
			continue
		}

		requiredPrivileges := requiredCap.GetRequiredPrivileges()
		entries := make([]string, 0, len(requiredPrivileges))
		for _, requiredPrivilege := range requiredPrivileges {
			key := ""
			ars := requiredPrivilege.GetRequired()
			switch typed := requiredPrivilege.(type) {
			case reqcap.RequiredPrivilegeOnParameter:
				key = typed.Param().Name()
			case reqcap.RequiredPrivilegeOnNode:
				key = fmt.Sprintf("\"%s\"", typed.GetName())
			default:
				continue
			}
			entries = append(entries, fmt.Sprintf("%s: [%s]", key, quoteAccessRights(ars)))
		}
		reqCapStrs = append(reqCapStrs, fmt.Sprintf("@ReqCap({%s})", strings.Join(entries, ", ")))
	}

	if len(reqCapStrs) == 0 {
		return ""
	}
	return fmt.Sprintf("%s%s\n", pmlstatement.Indent(indentLevel), strings.Join(reqCapStrs, "\n"))
}

func quoteAccessRights(ars accessright.AccessRightSet) string {
	items := make([]string, 0, len(ars))
	for ar := range ars {
		items = append(items, fmt.Sprintf("\"%s\"", ar))
	}
	slices.Sort(items)
	return strings.Join(items, ", ")
}

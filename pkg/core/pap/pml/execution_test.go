package pml_test

import (
	"errors"
	"slices"
	"testing"

	papgraph "github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/pap/pml"
	pmlexception "github.com/jtejido/ngac/pkg/core/pap/pml/exception"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestExecutionGraphPML(t *testing.T) {
	pap := newExecutionTestPAP(t)

	input := `
set resource access rights ["read", "write"]

create PC "pc1"

set properties of "pc1" to {"k": "v"}

create OA "oa1" in ["pc1"]
create OA "oa2" in ["pc1"]
create OA "oa3" in ["pc1"]

var descendants = ["oa1", "oa2", "oa3"]
create O "o1" in descendants

create UA "ua1" in ["pc1"]
create UA "ua2" in ["pc1"]
create UA "ua3" in ["pc1"]

var username = "u1"
create U username in ["ua1"]
assign username to ["ua2", "ua3"]

associate "ua1" to "oa1" with ["read", "write"]
associate "ua2" to "oa2" with ["read", "write"]
associate "ua3" to "oa3" with ["read", "write"]
`
	executePML(t, pap, input)

	requireNodeExists(t, pap, "pc1", "oa1", "oa2", "oa3", "ua1", "ua2", "ua3", "o1", "u1")
	requireNodeProperty(t, pap, "pc1", "k", "v")

	ascendants, err := pap.Query().Graph().GetAdjacentAscendants(util.ID("pc1"))
	if err != nil {
		t.Fatalf("GetAdjacentAscendants(pc1) error = %v", err)
	}
	requireContainsAllIDs(t, ascendants, util.IDs("ua1", "ua2", "ua3"))

	ascendants, err = pap.Query().Graph().GetAdjacentAscendants(util.ID("pc1"))
	if err != nil {
		t.Fatalf("GetAdjacentAscendants(pc1) error = %v", err)
	}
	requireContainsAllIDs(t, ascendants, util.IDs("oa1", "oa2", "oa3"))

	requireAdjacentDescendantsContain(t, pap, "ua1", "pc1")
	requireAdjacentDescendantsContain(t, pap, "ua2", "pc1")
	requireAdjacentDescendantsContain(t, pap, "ua3", "pc1")
	requireAdjacentDescendantsContain(t, pap, "oa1", "pc1")
	requireAdjacentDescendantsContain(t, pap, "oa2", "pc1")
	requireAdjacentDescendantsContain(t, pap, "oa3", "pc1")
	requireAdjacentDescendantsContainAll(t, pap, "u1", "ua1", "ua2", "ua3")
	requireAdjacentDescendantsContainAll(t, pap, "o1", "oa1", "oa2", "oa3")

	requireAssociation(t, pap, papgraph.NewAssociation(util.ID("ua1"), util.ID("oa1"), accessright.New("read", "write")))
	requireAssociation(t, pap, papgraph.NewAssociation(util.ID("ua2"), util.ID("oa2"), accessright.New("read", "write")))
	requireAssociation(t, pap, papgraph.NewAssociation(util.ID("ua3"), util.ID("oa3"), accessright.New("read", "write")))

	executePML(t, pap, `dissociate "ua1" from "oa1"`)
	associations, err := pap.Query().Graph().GetAssociationsWithSource(util.ID("ua1"))
	if err != nil {
		t.Fatalf("GetAssociationsWithSource(ua1) error = %v", err)
	}
	if len(associations) != 0 {
		t.Fatalf("expected no associations for ua1 after dissociate, got %v", associations)
	}

	executePML(t, pap, `deassign "u1" from ["ua1", "ua2"]`)
	requireAdjacentDescendantsMissingAll(t, pap, "u1", "ua1", "ua2")
	requireAdjacentAscendantsMissing(t, pap, "ua1", "u1")
	requireAdjacentAscendantsMissing(t, pap, "ua2", "u1")

	executePML(t, pap, `delete node "u1"`)
	requireNodeMissing(t, pap, "u1")

	executePML(t, pap, `deassign "o1" from ["oa1"]`)
	requireAdjacentDescendantsMissing(t, pap, "oa1", "oa1")
	requireAdjacentAscendantsMissing(t, pap, "oa1", "o1")

	executePML(t, pap, `delete node "o1"`)
	requireNodeMissing(t, pap, "o1")

	executePML(t, pap, `
delete node "ua1"
delete node "ua2"
delete node "ua3"
`)
	requireNodeMissing(t, pap, "ua1", "ua2", "ua3")

	executePML(t, pap, `
delete node "oa1"
delete node "oa2"
delete node "oa3"
`)
	requireNodeMissing(t, pap, "oa1", "oa2", "oa3")

	executePML(t, pap, `delete node "pc1"`)
	requireNodeMissing(t, pap, "pc1")
}

func TestExecutionIf(t *testing.T) {
	pap := newExecutionTestPAP(t)
	executePML(t, pap, `
var x = "test"
var y = "test"
if x == y {
	create PC "pc1"
}
`)
	requireNodeExists(t, pap, "pc1")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
var x = "test"
var y = "test"
var z = "test1"
if x == z {
	create PC "pc1"
} else if x == y {
	create PC "pc2"
}
`)
	requireNodeMissing(t, pap, "pc1")
	requireNodeExists(t, pap, "pc2")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
var x = "test"
var y = "test1"
var z = "test2"
if x == z {
	create PC "pc1"
} else if x == y {
	create PC "pc2"
} else {
	create PC "pc3"
}
`)
	requireNodeMissing(t, pap, "pc1", "pc2")
	requireNodeExists(t, pap, "pc3")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
var x = "test"
var y = "test1"
var z = "test2"
if x == y {
	create PC "pc1"
} else {
	create PC "pc2"
}
`)
	requireNodeMissing(t, pap, "pc1")
	requireNodeExists(t, pap, "pc2")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
var x = "test"
var y = "test1"
var z = "test2"
if x != y {
	create PC "pc1"
} else {
	create PC "pc2"
}
`)
	requireNodeExists(t, pap, "pc1")
	requireNodeMissing(t, pap, "pc2")
}

func TestExecutionForeach(t *testing.T) {
	pap := newExecutionTestPAP(t)
	executePML(t, pap, `
foreach x in ["pc1", "pc2", "pc3"] {
	create PC x
}
`)
	requireNodeExists(t, pap, "pc1", "pc2", "pc3")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
var m = {"k1": "pc1", "k2": "pc2", "k3": "pc3"}
foreach x, y in m {
	create PC y
}
`)
	requireNodeExists(t, pap, "pc1", "pc2", "pc3")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
foreach x, y in {"k1": ["pc1", "pc2"], "k2": ["pc3"]} {
	foreach z in y {
		create PC z
	}
}
`)
	requireNodeExists(t, pap, "pc1", "pc2", "pc3")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
foreach x, y in {"k1": ["pc1", "pc2"], "k2": ["pc3"]} {
	foreach z in y {
		create PC z
		break
	}
}
`)
	requireNodeExists(t, pap, "pc1", "pc3")
	requireNodeMissing(t, pap, "pc2")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
foreach x, y in {"k1": ["pc1", "pc2"], "k2": ["pc3"]} {
	foreach z in y {
		continue
		create PC z
	}
}
`)
	requireNodeMissing(t, pap, "pc1", "pc2", "pc3")

	pap = newExecutionTestPAP(t)
	executePML(t, pap, `
var a = "test"
var b = "test"
foreach x in ["pc1", "pc2", "pc3"] {
	if a == b {
		a = "test2"
		continue
	}

	create PC x
}
`)
	requireNodeMissing(t, pap, "pc1")
	requireNodeExists(t, pap, "pc2", "pc3")
}

func TestExecutionOperation(t *testing.T) {
	pap := newExecutionTestPAP(t)
	executePML(t, pap, `
adminop testFunc(any x) {
	create PC x
}

testFunc(x="pc1")
`)
	requireNodeExists(t, pap, "pc1")

	pap = newExecutionTestPAP(t)
	if _, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), `
adminop testFunc(any x) {
	create ua "ua1" in x
}

create pc "pc1"
testFunc(x="pc1")
`); err == nil {
		t.Fatal("ExecutePML() error = nil, want invalid descendant type error")
	}

	pap = newExecutionTestPAP(t)
	_, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), `
x := "hello"
adminop testFunc() {
	create PC x + " world"
}

testFunc()
`)
	var compilationErr *pmlexception.PMLCompilationException
	if !errors.As(err, &compilationErr) {
		t.Fatalf("ExecutePML() error = %v, want PMLCompilationException", err)
	}
	if len(compilationErr.Errors()) != 1 {
		t.Fatalf("PMLCompilationException errors = %d, want 1", len(compilationErr.Errors()))
	}
	if got := compilationErr.Errors()[0].ErrorMessage(); got != "unknown variable 'x' in scope" {
		t.Fatalf("PMLCompilationException message = %q, want %q", got, "unknown variable 'x' in scope")
	}
}

func TestExecutionMaps(t *testing.T) {
	pap := newExecutionTestPAP(t)
	executePML(t, pap, `
var m = {"k1": {"k1-1": {"k1-1-1": "v1"}}}
var x = m["k1"]["k1-1"]["k1-1-1"]
create PC x
`)

	pcs, err := pap.Query().Graph().GetPolicyClasses()
	if err != nil {
		t.Fatalf("GetPolicyClasses() error = %v", err)
	}
	if !slices.Contains(pcs, util.ID("v1")) {
		t.Fatalf("GetPolicyClasses() = %v, want to contain %d", pcs, util.ID("v1"))
	}
}

func TestExecutionArrayWithLiteral(t *testing.T) {
	pap := newExecutionTestPAP(t)
	executePML(t, pap, `set resource access rights ["read", "write"]`)

	ars, err := pap.Query().Operations().GetResourceAccessRights()
	if err != nil {
		t.Fatalf("GetResourceAccessRights() error = %v", err)
	}
	if !ars.Contains("read") {
		t.Fatalf("resource access rights = %v, want to contain read", ars)
	}

	if _, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), `set resource operations [["read", "write"], ["exec"]]`); err == nil {
		t.Fatal("ExecutePML() error = nil, want invalid nested resource access rights error")
	}
}

func TestExecutionDeleteNonExistentNode(t *testing.T) {
	pap := newExecutionTestPAP(t)
	if _, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), `delete node "pc1"`); err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
}

func TestExecutionDeleteProhibition(t *testing.T) {
	pap := newExecutionTestPAP(t)

	if err := pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")); err != nil {
		t.Fatalf("SetResourceAccessRights() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreatePolicyClass("pc1"); err != nil {
		t.Fatalf("CreatePolicyClass() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateUserAttribute("ua1", util.IDs("pc1")); err != nil {
		t.Fatalf("CreateUserAttribute() error = %v", err)
	}
	if _, err := pap.Modify().Graph().CreateObjectAttribute("oa1", util.IDs("pc1")); err != nil {
		t.Fatalf("CreateObjectAttribute() error = %v", err)
	}

	executePML(t, pap, `
create conj node prohibition "p1"
deny "ua1"
arset ["read"]
include ["oa1"]

create conj node prohibition "p2"
deny "ua1"
arset ["read"]
include ["oa1"]
`)

	executePML(t, pap, `delete prohibition "p1"`)

	prohibitions, err := pap.Query().Prohibitions().GetProhibitions()
	if err != nil {
		t.Fatalf("GetProhibitions() error = %v", err)
	}
	for _, prohibition := range prohibitions {
		if prohibition.Name == "p1" {
			t.Fatalf("expected prohibition p1 to be deleted, got %#v", prohibition)
		}
	}
}

func TestExecutionReturnValue(t *testing.T) {
	pap := newExecutionTestPAP(t)
	executePML(t, pap, `
adminop testFunc(string s) string {
	return s
}

create PC testFunc(s="test")
`)
	requireNodeExists(t, pap, "test")
}

func TestExecutionOverwriteOperationArg(t *testing.T) {
	pap := newExecutionTestPAP(t)
	executePML(t, pap, `
adminop testFunc(string s) string {
	s = "test2"
	return s
}

create PC testFunc(s="test")
`)
	requireNodeMissing(t, pap, "test")
	requireNodeExists(t, pap, "test2")
}

func newExecutionTestPAP(t *testing.T) *util.TestPAP {
	t.Helper()
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("NewTestPAP() error = %v", err)
	}
	return pap
}

func executePML(t *testing.T, pap *util.TestPAP, input string) any {
	t.Helper()
	out, err := executePMLWithError(pap, policyctx.UserNodeByName("u1"), input)
	if err != nil {
		t.Fatalf("ExecutePML() error = %v", err)
	}
	return out
}

func executePMLWithError(pap *util.TestPAP, author policyctx.UserContext, input string) (any, error) {
	return pml.Execute(pap.PAP, author, input)
}

func requireNodeExists(t *testing.T, pap *util.TestPAP, names ...string) {
	t.Helper()
	for _, name := range names {
		exists, err := pap.Query().Graph().NodeExistsByName(name)
		if err != nil {
			t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
		}
		if !exists {
			t.Fatalf("expected node %q to exist", name)
		}
	}
}

func requireNodeMissing(t *testing.T, pap *util.TestPAP, names ...string) {
	t.Helper()
	for _, name := range names {
		exists, err := pap.Query().Graph().NodeExistsByName(name)
		if err != nil {
			t.Fatalf("NodeExistsByName(%q) error = %v", name, err)
		}
		if exists {
			t.Fatalf("expected node %q to not exist", name)
		}
	}
}

func requireNodeProperty(t *testing.T, pap *util.TestPAP, name, key, want string) {
	t.Helper()
	node, err := pap.Query().Graph().GetNodeByName(name)
	if err != nil {
		t.Fatalf("GetNodeByName(%q) error = %v", name, err)
	}
	if got := node.GetProperties()[key]; got != want {
		t.Fatalf("node %q property %q = %q, want %q", name, key, got, want)
	}
}

func requireContainsAllIDs(t *testing.T, got, want []int64) {
	t.Helper()
	for _, id := range want {
		if !slices.Contains(got, id) {
			t.Fatalf("IDs %v do not contain %d", got, id)
		}
	}
}

func requireAdjacentDescendantsContain(t *testing.T, pap *util.TestPAP, nodeName, wantName string) {
	t.Helper()
	descendants, err := pap.Query().Graph().GetAdjacentDescendants(util.ID(nodeName))
	if err != nil {
		t.Fatalf("GetAdjacentDescendants(%q) error = %v", nodeName, err)
	}
	if !slices.Contains(descendants, util.ID(wantName)) {
		t.Fatalf("adjacent descendants of %q = %v, want to contain %q", nodeName, descendants, wantName)
	}
}

func requireAdjacentDescendantsContainAll(t *testing.T, pap *util.TestPAP, nodeName string, wantNames ...string) {
	t.Helper()
	descendants, err := pap.Query().Graph().GetAdjacentDescendants(util.ID(nodeName))
	if err != nil {
		t.Fatalf("GetAdjacentDescendants(%q) error = %v", nodeName, err)
	}
	for _, wantName := range wantNames {
		if !slices.Contains(descendants, util.ID(wantName)) {
			t.Fatalf("adjacent descendants of %q = %v, want to contain %q", nodeName, descendants, wantName)
		}
	}
}

func requireAdjacentDescendantsMissingAll(t *testing.T, pap *util.TestPAP, nodeName string, missingNames ...string) {
	t.Helper()
	descendants, err := pap.Query().Graph().GetAdjacentDescendants(util.ID(nodeName))
	if err != nil {
		t.Fatalf("GetAdjacentDescendants(%q) error = %v", nodeName, err)
	}
	for _, missingName := range missingNames {
		if slices.Contains(descendants, util.ID(missingName)) {
			t.Fatalf("adjacent descendants of %q = %v, expected to not contain %q", nodeName, descendants, missingName)
		}
	}
}

func requireAdjacentDescendantsMissing(t *testing.T, pap *util.TestPAP, nodeName, missingName string) {
	t.Helper()
	descendants, err := pap.Query().Graph().GetAdjacentDescendants(util.ID(nodeName))
	if err != nil {
		t.Fatalf("GetAdjacentDescendants(%q) error = %v", nodeName, err)
	}
	if slices.Contains(descendants, util.ID(missingName)) {
		t.Fatalf("adjacent descendants of %q = %v, expected to not contain %q", nodeName, descendants, missingName)
	}
}

func requireAdjacentAscendantsMissing(t *testing.T, pap *util.TestPAP, nodeName, missingName string) {
	t.Helper()
	ascendants, err := pap.Query().Graph().GetAdjacentAscendants(util.ID(nodeName))
	if err != nil {
		t.Fatalf("GetAdjacentAscendants(%q) error = %v", nodeName, err)
	}
	if slices.Contains(ascendants, util.ID(missingName)) {
		t.Fatalf("adjacent ascendants of %q = %v, expected to not contain %q", nodeName, ascendants, missingName)
	}
}

func requireAssociation(t *testing.T, pap *util.TestPAP, want papgraph.Association) {
	t.Helper()
	got, err := pap.Query().Graph().GetAssociationsWithSource(want.Source())
	if err != nil {
		t.Fatalf("GetAssociationsWithSource(%d) error = %v", want.Source(), err)
	}
	if len(got) != 1 {
		t.Fatalf("GetAssociationsWithSource(%d) = %v, want 1 association", want.Source(), got)
	}
	if got[0].Source() != want.Source() || got[0].Target() != want.Target() {
		t.Fatalf("association = (%d -> %d), want (%d -> %d)", got[0].Source(), got[0].Target(), want.Source(), want.Target())
	}
	if len(got[0].AccessRightSet()) != len(want.AccessRightSet()) {
		t.Fatalf("association access rights = %v, want %v", got[0].AccessRightSet(), want.AccessRightSet())
	}
	for ar := range want.AccessRightSet() {
		if !got[0].AccessRightSet().Contains(ar) {
			t.Fatalf("association access rights = %v, want to contain %q", got[0].AccessRightSet(), ar)
		}
	}
}

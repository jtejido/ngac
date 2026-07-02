package testsuite

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	commonprohibition "github.com/jtejido/ngac/pkg/core/common/prohibition"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
)

func RunProhibitionsQuerierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("GetAll", func(t *testing.T) {
		pap := newPAP(t)
		ids := setupBasicProhibitionsFixture(t, pap)

		requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition(
			"label1",
			ids["subject"],
			New("read"),
			map[int64]struct{}{ids["oa1"]: {}},
			map[int64]struct{}{ids["oa2"]: {}},
			true,
		))
		requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition(
			"label2",
			ids["subject"],
			New("read"),
			map[int64]struct{}{ids["oa3"]: {}},
			map[int64]struct{}{ids["oa4"]: {}},
			true,
		))

		prohibitions, err := pap.Query().Prohibitions().GetProhibitions()
		requireNoErr(t, err)
		if len(prohibitions) != 2 {
			t.Fatalf("expected 2 prohibitions, got %d", len(prohibitions))
		}

		for _, p := range prohibitions {
			switch p.Name {
			case "label1":
				requireNodeProhibitionValue(t, p, ids["subject"], New("read"), ids["oa1"], ids["oa2"], true)
			case "label2":
				requireNodeProhibitionValue(t, p, ids["subject"], New("read"), ids["oa3"], ids["oa4"], true)
			default:
				t.Fatalf("unexpected prohibition %q", p.Name)
			}
		}
	})

	t.Run("GetNodeProhibitions", func(t *testing.T) {
		pap := newPAP(t)
		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		requireNoErr(t, err)
		subject1, err := pap.Modify().Graph().CreateUserAttribute("subject1", []int64{pc1})
		requireNoErr(t, err)
		subject2, err := pap.Modify().Graph().CreateUserAttribute("subject2", []int64{pc1})
		requireNoErr(t, err)
		oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErr(t, err)
		oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
		requireNoErr(t, err)
		oa3, err := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1})
		requireNoErr(t, err)
		oa4, err := pap.Modify().Graph().CreateObjectAttribute("oa4", []int64{pc1})
		requireNoErr(t, err)
		requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(New("read", "write")))

		requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("label1", subject1, New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{oa2: {}}, true))
		requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("label2", subject2, New("read"), map[int64]struct{}{oa3: {}}, map[int64]struct{}{oa4: {}}, true))

		pros, err := pap.Query().Prohibitions().GetNodeProhibitions(subject1)
		requireNoErr(t, err)
		if len(pros) != 1 {
			t.Fatalf("expected 1 prohibition, got %d", len(pros))
		}

		requireNodeProhibitionValue(t, pros[0], subject1, New("read"), oa1, oa2, true)
	})

	t.Run("GetProhibition", func(t *testing.T) {
		pap := newPAP(t)

		_, err := pap.Query().Prohibitions().GetProhibition("pro1")
		requireErrorAs[*exception.ProhibitionDoesNotExistException](t, err)

		ids := setupBasicProhibitionsFixture(t, pap)
		requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("label1", ids["subject"], New("read"), map[int64]struct{}{ids["oa1"]: {}}, map[int64]struct{}{ids["oa2"]: {}}, true))
		requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("label2", ids["subject"], New("read"), map[int64]struct{}{ids["oa3"]: {}}, map[int64]struct{}{ids["oa4"]: {}}, true))

		p, err := pap.Query().Prohibitions().GetProhibition("label1")
		requireNoErr(t, err)
		requireNodeProhibitionValue(t, *p, ids["subject"], New("read"), ids["oa1"], ids["oa2"], true)
	})

	t.Run("ProhibitionExists", func(t *testing.T) {
		pap := newPAP(t)
		pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		requireNoErr(t, err)
		subject, err := pap.Modify().Graph().CreateUserAttribute("subject", []int64{pc1})
		requireNoErr(t, err)
		oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
		requireNoErr(t, err)
		requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(New("read", "write")))
		requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("label1", subject, New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{}, true))

		exists, err := pap.Query().Prohibitions().ProhibitionExists("label1")
		requireNoErr(t, err)
		if !exists {
			t.Fatal("expected label1 to exist")
		}

		exists, err = pap.Query().Prohibitions().ProhibitionExists("label2")
		requireNoErr(t, err)
		if exists {
			t.Fatal("expected label2 not to exist")
		}
	})
}

func New(values ...string) accessright.AccessRightSet {
	return accessright.New(values...)
}

func setupBasicProhibitionsFixture(t *testing.T, pap *corepap.PAP) map[string]int64 {
	t.Helper()
	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	requireNoErr(t, err)
	subject, err := pap.Modify().Graph().CreateUserAttribute("subject", []int64{pc1})
	requireNoErr(t, err)
	oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
	requireNoErr(t, err)
	oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
	requireNoErr(t, err)
	oa3, err := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1})
	requireNoErr(t, err)
	oa4, err := pap.Modify().Graph().CreateObjectAttribute("oa4", []int64{pc1})
	requireNoErr(t, err)
	requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(New("read", "write")))
	return map[string]int64{
		"pc1":     pc1,
		"subject": subject,
		"oa1":     oa1,
		"oa2":     oa2,
		"oa3":     oa3,
		"oa4":     oa4,
	}
}

func requireNodeProhibitionValue(t *testing.T, p commonprohibition.Prohibition, wantSubject int64, wantAR accessright.AccessRightSet, wantInc, wantExc int64, wantConj bool) {
	t.Helper()
	nodeID, ok := p.SubjectNodeID()
	if !ok {
		t.Fatalf("expected node prohibition subject on %+v", p)
	}
	if nodeID != wantSubject {
		t.Fatalf("expected subject %d, got %d", wantSubject, nodeID)
	}
	if !equalAccessRightSet(p.AccessRights(), wantAR) {
		t.Fatalf("expected access rights %v, got %v", wantAR, p.AccessRights())
	}
	if p.Conjunctive() != wantConj {
		t.Fatalf("expected conjunctive=%v, got %v", wantConj, p.Conjunctive())
	}
	if _, ok := p.Inclusions()[wantInc]; !ok {
		t.Fatalf("expected inclusion %d in %v", wantInc, p.Inclusions())
	}
	if _, ok := p.Exclusions()[wantExc]; !ok {
		t.Fatalf("expected exclusion %d in %v", wantExc, p.Exclusions())
	}
}

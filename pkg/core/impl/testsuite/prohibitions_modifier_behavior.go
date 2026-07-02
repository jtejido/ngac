package testsuite

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/util"
)

func RunProhibitionsModifierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("CreateProhibition", func(t *testing.T) {
		t.Run("ProhibitionExistsException", func(t *testing.T) {
			pap := newPAP(t)
			pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
			requireNoErr(t, err)
			subject, err := pap.Modify().Graph().CreateUserAttribute("subject", []int64{pc1})
			requireNoErr(t, err)

			requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("pro1", subject, New(), map[int64]struct{}{}, map[int64]struct{}{}, false))
			err = pap.Modify().Prohibitions().CreateNodeProhibition("pro1", subject, New(), map[int64]struct{}{}, map[int64]struct{}{}, false)
			requireErrorAs[*exception.ProhibitionExistsException](t, err)
		})

		t.Run("ProhibitionSubjectDoesNotExistException", func(t *testing.T) {
			pap := newPAP(t)
			err := pap.Modify().Prohibitions().CreateNodeProhibition("pro1", util.ID("subject"), New("admin:*"), map[int64]struct{}{}, map[int64]struct{}{}, false)
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("UnknownAccessRightException", func(t *testing.T) {
			pap := newPAP(t)
			pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
			requireNoErr(t, err)
			subject, err := pap.Modify().Graph().CreateUserAttribute("subject", []int64{pc1})
			requireNoErr(t, err)

			err = pap.Modify().Prohibitions().CreateNodeProhibition("pro1", subject, New("read"), map[int64]struct{}{}, map[int64]struct{}{}, false)
			requireErrorAs[*exception.UnknownAccessRightException](t, err)
		})

		t.Run("ProhibitionContainerDoesNotExistException", func(t *testing.T) {
			pap := newPAP(t)
			pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
			requireNoErr(t, err)
			subject, err := pap.Modify().Graph().CreateUserAttribute("subject", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(New("read")))

			err = pap.Modify().Prohibitions().CreateNodeProhibition(
				"pro1",
				subject,
				New("read"),
				map[int64]struct{}{},
				map[int64]struct{}{util.ID("oa1"): {}},
				false,
			)
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newPAP(t)
			pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
			requireNoErr(t, err)
			subject, err := pap.Modify().Graph().CreateUserAttribute("subject", []int64{pc1})
			requireNoErr(t, err)
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(New("read", "write")))

			requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition(
				"pro1",
				subject,
				New("read"),
				map[int64]struct{}{oa1: {}},
				map[int64]struct{}{oa2: {}},
				true,
			))

			p, err := pap.Query().Prohibitions().GetProhibition("pro1")
			requireNoErr(t, err)
			if p.Name != "pro1" {
				t.Fatalf("name = %q, want %q", p.Name, "pro1")
			}
			if p.NodeID == nil || *p.NodeID != subject {
				t.Fatalf("node subject = %v, want %d", p.NodeID, subject)
			}
			if !equalAccessRightSet(p.AccessRightSet, New("read")) {
				t.Fatalf("access right set = %v, want %v", p.AccessRightSet, New("read"))
			}
			if !p.IsConjunctive {
				t.Fatal("expected conjunctive prohibition")
			}
			if _, ok := p.InclusionSet[oa1]; !ok {
				t.Fatalf("expected inclusion %d in %v", oa1, p.InclusionSet)
			}
			if _, ok := p.ExclusionSet[oa2]; !ok {
				t.Fatalf("expected exclusion %d in %v", oa2, p.ExclusionSet)
			}
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newPAP(t)
			ids := setupProhibitionModifierFixture(t, pap)

			requireNoErr(t, pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Prohibitions().CreateNodeProhibition("p1", ids["subject"], New("read"), map[int64]struct{}{ids["oa1"]: {}}, map[int64]struct{}{}, true); err != nil {
					return err
				}
				return tx.Modify().Prohibitions().CreateNodeProhibition("p2", ids["subject"], New("read"), map[int64]struct{}{ids["oa2"]: {}}, map[int64]struct{}{}, true)
			}))

			err := pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Prohibitions().CreateNodeProhibition("p3", ids["subject"], New("read"), map[int64]struct{}{ids["oa3"]: {}}, map[int64]struct{}{}, true); err != nil {
					return err
				}
				if err := tx.Modify().Prohibitions().CreateNodeProhibition("p4", ids["subject"], New("read"), map[int64]struct{}{ids["oa4"]: {}}, map[int64]struct{}{}, true); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			_, err = pap.Query().Prohibitions().GetProhibition("p1")
			requireNoErr(t, err)
			_, err = pap.Query().Prohibitions().GetProhibition("p2")
			requireNoErr(t, err)
			_, err = pap.Query().Prohibitions().GetProhibition("p3")
			requireErrorAs[*exception.ProhibitionDoesNotExistException](t, err)
			_, err = pap.Query().Prohibitions().GetProhibition("p4")
			requireErrorAs[*exception.ProhibitionDoesNotExistException](t, err)
		})
	})

	t.Run("DeleteProhibition", func(t *testing.T) {
		t.Run("NonExistingProhibitionDoesNotThrowException", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErr(t, pap.Modify().Prohibitions().DeleteProhibition("pro1"))
		})

		t.Run("Success", func(t *testing.T) {
			pap := newPAP(t)
			pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
			requireNoErr(t, err)
			subject, err := pap.Modify().Graph().CreateUserAttribute("subject", []int64{pc1})
			requireNoErr(t, err)
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(New("read", "write")))
			requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("pro1", subject, New("read"), map[int64]struct{}{oa1: {}}, map[int64]struct{}{oa2: {}}, true))

			_, err = pap.Query().Prohibitions().GetProhibition("pro1")
			requireNoErr(t, err)

			requireNoErr(t, pap.Modify().Prohibitions().DeleteProhibition("pro1"))

			_, err = pap.Query().Prohibitions().GetProhibition("pro1")
			requireErrorAs[*exception.ProhibitionDoesNotExistException](t, err)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newPAP(t)
			ids := setupProhibitionModifierFixture(t, pap)
			requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("p1", ids["subject"], New("read"), map[int64]struct{}{ids["oa1"]: {}}, map[int64]struct{}{}, true))
			requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("p2", ids["subject"], New("read"), map[int64]struct{}{ids["oa2"]: {}}, map[int64]struct{}{}, true))

			err := pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Prohibitions().DeleteProhibition("p1"); err != nil {
					return err
				}
				if err := tx.Modify().Prohibitions().DeleteProhibition("p2"); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			_, err = pap.Query().Prohibitions().GetProhibition("p1")
			requireNoErr(t, err)
			_, err = pap.Query().Prohibitions().GetProhibition("p2")
			requireNoErr(t, err)
		})
	})
}

func setupProhibitionModifierFixture(t *testing.T, pap *corepap.PAP) map[string]int64 {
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
		"subject": subject,
		"oa1":     oa1,
		"oa2":     oa2,
		"oa3":     oa3,
		"oa4":     oa4,
	}
}

package testsuite

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/obligation"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/event"
	"github.com/jtejido/ngac/pkg/core/pap/obligation/response"
	policyctx "github.com/jtejido/ngac/pkg/core/pap/query/model/context"
	"github.com/jtejido/ngac/pkg/core/util"
)

func RunObligationsModifierBehaviorTests(t *testing.T, newPAP func(*testing.T) *corepap.PAP) {
	t.Helper()

	t.Run("CreateObligation", func(t *testing.T) {
		t.Run("ObligationNameExistsException", func(t *testing.T) {
			pap := newPAP(t)
			author := createObligationModifierAuthor(t, pap)
			ob := newModifierTestObligation(author, "obl1")

			requireNoErr(t, pap.Modify().Obligations().CreateObligation(ob.Author(), ob.Name(), ob.EventPattern(), ob.Response()))
			err := pap.Modify().Obligations().CreateObligation(ob.Author(), ob.Name(), ob.EventPattern(), ob.Response())
			requireErrorAs[*exception.ObligationNameExistsException](t, err)
		})

		t.Run("AuthorNodeDoesNotExistException", func(t *testing.T) {
			pap := newPAP(t)
			err := pap.Modify().Obligations().CreateObligation(policyctx.UserNodeByID(util.ID("u1")), "test", event.EventPattern{}, response.NewObligationResponse("", nil))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newPAP(t)
			author := createObligationModifierAuthor(t, pap)
			ob := newModifierTestObligation(author, "obl1")

			requireNoErr(t, pap.Modify().Obligations().CreateObligation(ob.Author(), ob.Name(), ob.EventPattern(), ob.Response()))

			stored, err := pap.Query().Obligations().GetObligation(ob.Name())
			requireNoErr(t, err)
			requireObligationEqual(t, ob, *stored)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newPAP(t)
			author := createObligationModifierAuthor(t, pap)
			ob1 := newModifierTestObligation(author, "ob1")
			ob2 := newModifierTestObligation(author, "ob2")
			ob3 := newModifierTestObligation(author, "ob3")
			ob4 := newModifierTestObligation(author, "ob4")

			requireNoErr(t, pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Obligations().CreateObligation(ob1.Author(), ob1.Name(), ob1.EventPattern(), ob1.Response()); err != nil {
					return err
				}
				return tx.Modify().Obligations().CreateObligation(ob2.Author(), ob2.Name(), ob2.EventPattern(), ob2.Response())
			}))

			err := pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Obligations().CreateObligation(ob3.Author(), ob3.Name(), ob3.EventPattern(), ob3.Response()); err != nil {
					return err
				}
				if err := tx.Modify().Obligations().CreateObligation(ob4.Author(), ob4.Name(), ob4.EventPattern(), ob4.Response()); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			_, err = pap.Query().Obligations().GetObligation("ob1")
			requireNoErr(t, err)
			_, err = pap.Query().Obligations().GetObligation("ob2")
			requireNoErr(t, err)
			_, err = pap.Query().Obligations().GetObligation("ob3")
			requireErrorAs[*exception.ObligationDoesNotExistException](t, err)
			_, err = pap.Query().Obligations().GetObligation("ob4")
			requireErrorAs[*exception.ObligationDoesNotExistException](t, err)
		})
	})

	t.Run("DeleteObligation", func(t *testing.T) {
		t.Run("DeleteNonExistingObligationDoesNotThrow", func(t *testing.T) {
			pap := newPAP(t)
			requireNoErr(t, pap.Modify().Obligations().DeleteObligation("obl1"))
		})

		t.Run("Success", func(t *testing.T) {
			pap := newPAP(t)
			author := createObligationModifierAuthor(t, pap)
			ob1 := newModifierTestObligation(author, "ob1")

			requireNoErr(t, pap.Modify().Obligations().CreateObligation(ob1.Author(), ob1.Name(), ob1.EventPattern(), ob1.Response()))
			requireNoErr(t, pap.Modify().Obligations().DeleteObligation(ob1.Name()))

			_, err := pap.Query().Obligations().GetObligation(ob1.Name())
			requireErrorAs[*exception.ObligationDoesNotExistException](t, err)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newPAP(t)
			author := createObligationModifierAuthor(t, pap)
			ob1 := newModifierTestObligation(author, "ob1")
			ob2 := newModifierTestObligation(author, "ob2")

			requireNoErr(t, pap.Modify().Obligations().CreateObligation(ob1.Author(), ob1.Name(), ob1.EventPattern(), ob1.Response()))
			requireNoErr(t, pap.Modify().Obligations().CreateObligation(ob2.Author(), ob2.Name(), ob2.EventPattern(), ob2.Response()))

			err := pap.RunTx(func(tx *corepap.PAP) error {
				if err := tx.Modify().Obligations().DeleteObligation("ob1"); err != nil {
					return err
				}
				if err := tx.Modify().Obligations().DeleteObligation("ob2"); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			_, err = pap.Query().Obligations().GetObligation("ob1")
			requireNoErr(t, err)
			_, err = pap.Query().Obligations().GetObligation("ob2")
			requireNoErr(t, err)
		})
	})
}

func createObligationModifierAuthor(t *testing.T, pap *corepap.PAP) policyctx.NodeUserContext {
	t.Helper()
	pc1, err := pap.Modify().Graph().CreatePolicyClass("pc1")
	requireNoErr(t, err)
	ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
	requireNoErr(t, err)
	u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
	requireNoErr(t, err)
	return policyctx.UserNodeByID(u1)
}

func newModifierTestObligation(author policyctx.NodeUserContext, name string) obligation.Obligation {
	return obligation.NewObligation(
		author,
		name,
		event.NewEventPattern(struct{}{}, struct{}{}),
		response.NewObligationResponse("evtCtx", nil),
	)
}

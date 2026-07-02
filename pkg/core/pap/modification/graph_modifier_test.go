package modification_test

import (
	"errors"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	nodeprops "github.com/jtejido/ngac/pkg/core/common/graph/node"
	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	corepap "github.com/jtejido/ngac/pkg/core/pap"
	"github.com/jtejido/ngac/pkg/core/pap/graph"
	"github.com/jtejido/ngac/pkg/core/pap/operation/accessright"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestGraphModifier(t *testing.T) {
	t.Run("CreatePolicyClass", func(t *testing.T) {
		t.Run("NodeNameExistsException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			_, err := pap.Modify().Graph().CreatePolicyClass("pc1")
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreatePolicyClass("pc2")
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreatePolicyClass("pc1")
			requireErrorAs[*exception.NodeNameExistsException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			_, err := pap.Modify().Graph().CreatePolicyClass("pc1")
			requireNoErr(t, err)
			requireNodeExists(t, pap, "pc1", true)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				_, err := pap.Modify().Graph().CreatePolicyClass("pc1")
				return err
			}))
			err := pap.RunTx(func(_ *corepap.PAP) error {
				if _, err := pap.Modify().Graph().CreatePolicyClass("pc2"); err != nil {
					return err
				}
				if _, err := pap.Modify().Graph().CreatePolicyClass("pc3"); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)
			requireNodeExists(t, pap, "pc1", true)
			requireNodeExists(t, pap, "pc2", false)
			requireNodeExists(t, pap, "pc3", false)
		})
	})

	t.Run("CreateObjectAttribute", func(t *testing.T) {
		t.Run("NodeNameExistsException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			_, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireErrorAs[*exception.NodeNameExistsException](t, err)
		})

		t.Run("NodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			_, err := pap.Modify().Graph().CreateObjectAttribute("oa1", mustIDs(t, pap, "pc1"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)

			pc1 := createPC(t, pap, "pc1")
			_, err = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1, mustID(t, pap, "pc2")})
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("InvalidAssignmentException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{ua1})
			requireErrorAs[*exception.InvalidAssignmentException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().SetNodeProperties(oa2, nodeprops.ToProperties("k", "v")))

			requireNodeExists(t, pap, "oa1", true)
			requireNodeExists(t, pap, "oa2", true)
			node, err := pap.Query().Graph().GetNodeByName("oa2")
			requireNoErr(t, err)
			if got := node.GetProperties()["k"]; got != "v" {
				t.Fatalf("expected property v, got %q", got)
			}

			requireContainsID(t, mustAdjacentAsc(t, pap, pc1), oa1)
			requireContainsID(t, mustAdjacentAsc(t, pap, oa1), oa2)
			requireContainsID(t, mustAdjacentDesc(t, pap, oa1), pc1)
			requireContainsID(t, mustAdjacentDesc(t, pap, oa2), oa1)
		})

		t.Run("NoAssignments", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			_ = createPC(t, pap, "pc1")
			_, err := pap.Modify().Graph().CreateObjectAttribute("oa1", nil)
			requireErrorAs[*exception.DisconnectedNodeException](t, err)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				_, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
				return err
			}))
			err := pap.RunTx(func(_ *corepap.PAP) error {
				if _, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1}); err != nil {
					return err
				}
				if _, err := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{pc1}); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)
			requireNodeExists(t, pap, "oa1", true)
			requireNodeExists(t, pap, "oa2", false)
			requireNodeExists(t, pap, "oa3", false)
		})
	})

	t.Run("CreateUserAttribute", func(t *testing.T) {
		t.Run("NodeNameExistsException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			_, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateObjectAttribute("ua1", []int64{pc1})
			requireErrorAs[*exception.NodeNameExistsException](t, err)
		})

		t.Run("NodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			_, err := pap.Modify().Graph().CreateUserAttribute("ua1", mustIDs(t, pap, "pc1"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)

			pc1 := createPC(t, pap, "pc1")
			_, err = pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1, mustID(t, pap, "pc2")})
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("InvalidAssignmentException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateUserAttribute("ua1", []int64{oa1})
			requireErrorAs[*exception.InvalidAssignmentException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{ua1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().SetNodeProperties(ua2, nodeprops.ToProperties("k", "v")))

			requireNodeExists(t, pap, "ua1", true)
			requireNodeExists(t, pap, "ua2", true)
			node, err := pap.Query().Graph().GetNodeByName("ua2")
			requireNoErr(t, err)
			if got := node.GetProperties()["k"]; got != "v" {
				t.Fatalf("expected property v, got %q", got)
			}

			requireContainsID(t, mustAdjacentAsc(t, pap, pc1), ua1)
			requireContainsID(t, mustAdjacentDesc(t, pap, ua1), pc1)
			requireContainsID(t, mustAdjacentAsc(t, pap, ua1), ua2)
			requireContainsID(t, mustAdjacentDesc(t, pap, ua2), ua1)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				_, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
				return err
			}))
			err := pap.RunTx(func(_ *corepap.PAP) error {
				if _, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1}); err != nil {
					return err
				}
				if _, err := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{pc1}); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)
			requireNodeExists(t, pap, "ua1", true)
			requireNodeExists(t, pap, "ua2", false)
			requireNodeExists(t, pap, "ua3", false)
		})
	})

	t.Run("CreateObject", func(t *testing.T) {
		t.Run("NodeNameExistsException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireErrorAs[*exception.NodeNameExistsException](t, err)
		})

		t.Run("NodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			_, err := pap.Modify().Graph().CreateObject("o1", mustIDs(t, pap, "oa1"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)

			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateObjectAttribute("o1", []int64{oa1, mustID(t, pap, "oa2")})
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("InvalidAssignmentException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateObjectAttribute("o1", []int64{ua1})
			requireErrorAs[*exception.InvalidAssignmentException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			o1, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().SetNodeProperties(o1, nodeprops.ToProperties("k", "v")))

			requireNodeExists(t, pap, "o1", true)
			node, err := pap.Query().Graph().GetNodeByName("o1")
			requireNoErr(t, err)
			if got := node.GetProperties()["k"]; got != "v" {
				t.Fatalf("expected property v, got %q", got)
			}

			requireContainsID(t, mustAdjacentAsc(t, pap, oa1), o1)
			requireContainsID(t, mustAdjacentDesc(t, pap, o1), oa1)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				_, err := pap.Modify().Graph().CreateObject("o1", []int64{oa1})
				return err
			}))
			err = pap.RunTx(func(_ *corepap.PAP) error {
				if _, err := pap.Modify().Graph().CreateObject("o2", []int64{oa1}); err != nil {
					return err
				}
				if _, err := pap.Modify().Graph().CreateObject("o3", []int64{oa1}); err != nil {
					return err
				}
				return exception.NewPMException("test")
			})
			if err == nil || err.Error() != "test" {
				t.Fatalf("expected PMException test, got %v", err)
			}
			requireNodeExists(t, pap, "o1", true)
			requireNodeExists(t, pap, "o2", false)
			requireNodeExists(t, pap, "o3", false)
		})
	})

	t.Run("CreateUser", func(t *testing.T) {
		t.Run("NodeNameExistsException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			requireErrorAs[*exception.NodeNameExistsException](t, err)
		})

		t.Run("NodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			_, err := pap.Modify().Graph().CreateUser("u1", mustIDs(t, pap, "ua1"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)

			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateUser("u1", []int64{ua1, mustID(t, pap, "ua2")})
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("InvalidAssignmentException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateUser("u1", []int64{oa1})
			requireErrorAs[*exception.InvalidAssignmentException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			u1, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().SetNodeProperties(u1, nodeprops.ToProperties("k", "v")))

			requireNodeExists(t, pap, "u1", true)
			node, err := pap.Query().Graph().GetNodeByName("u1")
			requireNoErr(t, err)
			if got := node.GetProperties()["k"]; got != "v" {
				t.Fatalf("expected property v, got %q", got)
			}

			requireContainsID(t, mustAdjacentAsc(t, pap, ua1), u1)
			requireContainsID(t, mustAdjacentDesc(t, pap, u1), ua1)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				_, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
				return err
			}))
			err = pap.RunTx(func(_ *corepap.PAP) error {
				if _, err := pap.Modify().Graph().CreateUser("u2", []int64{ua1}); err != nil {
					return err
				}
				if _, err := pap.Modify().Graph().CreateUser("u3", []int64{ua1}); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)
			requireNodeExists(t, pap, "u1", true)
			requireNodeExists(t, pap, "u2", false)
			requireNodeExists(t, pap, "u3", false)
		})
	})

	t.Run("SetNodeProperties", func(t *testing.T) {
		t.Run("NodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			err := func() error {
				return pap.Modify().Graph().SetNodeProperties(mustID(t, pap, "oa1"), nodeprops.NoProperties)
			}()
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("SuccessEmptyProperties", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			requireNoErr(t, pap.Modify().Graph().SetNodeProperties(pc1, nodeprops.NoProperties))
			node, err := pap.Query().Graph().GetNodeByName("pc1")
			requireNoErr(t, err)
			if len(node.GetProperties()) != 0 {
				t.Fatalf("expected empty properties, got %v", node.GetProperties())
			}
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			requireNoErr(t, pap.Modify().Graph().SetNodeProperties(pc1, nodeprops.ToProperties("k", "v")))
			node, err := pap.Query().Graph().GetNodeByName("pc1")
			requireNoErr(t, err)
			if got := node.GetProperties()["k"]; got != "v" {
				t.Fatalf("expected property v, got %q", got)
			}
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				_, err := pap.Modify().Graph().CreateUser("u1", []int64{ua1})
				return err
			}))
			err = pap.RunTx(func(_ *corepap.PAP) error {
				if _, err := pap.Modify().Graph().CreateUser("u2", []int64{ua1}); err != nil {
					return err
				}
				if _, err := pap.Modify().Graph().CreateUser("u3", []int64{ua1}); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)
			requireNodeExists(t, pap, "u1", true)
			requireNodeExists(t, pap, "u2", false)
			requireNodeExists(t, pap, "u3", false)
		})
	})

	t.Run("DeleteNode", func(t *testing.T) {
		t.Run("NodeDoesNotExistDoesNotThrowException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			requireNoErr(t, pap.Modify().Graph().DeleteNode(0))
		})

		t.Run("NodeHasAscendantsException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			_, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			err = pap.Modify().Graph().DeleteNode(pc1)
			requireErrorAs[*exception.NodeHasAscendantsException](t, err)
		})

		t.Run("DeleteNodeWithProhibitionsAndObligations", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateUser("u1", []int64{ua2})
			requireNoErr(t, err)
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Prohibitions().CreateNodeProhibition("pro1", ua1, accessright.New(), nil, map[int64]struct{}{oa1: {}}, true))

			err = pap.Modify().Graph().DeleteNode(ua1)
			requireErrorAs[*exception.NodeReferencedInProhibitionException](t, err)
			err = pap.Modify().Graph().DeleteNode(oa1)
			requireErrorAs[*exception.NodeReferencedInProhibitionException](t, err)

			requireNoErr(t, pap.Modify().Prohibitions().DeleteProhibition("pro1"))
		})

		t.Run("SuccessPolicyClass", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			requireNoErr(t, pap.Modify().Graph().DeleteNode(pc1))
			requireNodeExists(t, pap, "pc1", false)
		})

		t.Run("SuccessObjectAttribute", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().DeleteNode(oa1))
			requireNodeExists(t, pap, "oa1", false)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			requireNoErr(t, err)
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().Associate(ua2, oa1, accessright.New("*")))

			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				return pap.Modify().Graph().DeleteNode(ua1)
			}))
			err = pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().DeleteNode(ua2); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			requireNodeExists(t, pap, "ua2", true)
			isAscendant, err := pap.Query().Graph().IsAscendant(ua2, pc1)
			requireNoErr(t, err)
			if !isAscendant {
				t.Fatal("expected ua2 to remain ascendant of pc1")
			}
			requireAssociationContains(t, mustAssociationsWithSource(t, pap, ua2), ua2, oa1, accessright.New("*"))
			requireNodeExists(t, pap, "ua1", false)
		})
	})

	t.Run("Assign", func(t *testing.T) {
		t.Run("AscNodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			err := pap.Modify().Graph().Assign(mustID(t, pap, "oa1"), mustIDs(t, pap, "pc1"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("DescNodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			err = pap.Modify().Graph().Assign(oa1, mustIDs(t, pap, "oa2"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("AssignmentExistsDoesNothing", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().Assign(oa1, []int64{pc1}))
		})

		t.Run("InvalidAssignmentException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			_, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			err = pap.Modify().Graph().Assign(ua1, mustIDs(t, pap, "oa1"))
			requireErrorAs[*exception.InvalidAssignmentException](t, err)
		})

		t.Run("AssignmentCausesLoopException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{oa1})
			requireNoErr(t, err)
			oa3, err := pap.Modify().Graph().CreateObjectAttribute("oa3", []int64{oa2})
			requireNoErr(t, err)

			requireErrorAs[*exception.AssignmentCausesLoopException](t, pap.Modify().Graph().Assign(oa1, []int64{oa2}))
			requireErrorAs[*exception.AssignmentCausesLoopException](t, pap.Modify().Graph().Assign(oa1, []int64{oa1}))
			requireErrorAs[*exception.AssignmentCausesLoopException](t, pap.Modify().Graph().Assign(oa1, []int64{oa3}))
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().Assign(oa2, []int64{oa1}))
			requireContainsID(t, mustAdjacentDesc(t, pap, oa2), oa1)
			requireContainsID(t, mustAdjacentAsc(t, pap, oa1), oa2)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			requireNoErr(t, err)
			ua3, err := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{pc1})
			requireNoErr(t, err)
			ua4, err := pap.Modify().Graph().CreateUserAttribute("ua4", []int64{pc1})
			requireNoErr(t, err)

			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().Assign(ua4, []int64{ua1}); err != nil {
					return err
				}
				return pap.Modify().Graph().Assign(ua4, []int64{ua2})
			}))
			err = pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().Assign(ua4, []int64{ua3}); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			requireIsAscendant(t, pap, ua4, ua1, true)
			requireIsAscendant(t, pap, ua4, ua2, true)
			requireIsAscendant(t, pap, ua4, ua3, false)
		})

		t.Run("OneDescendantIsAlreadyAssigned", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			requireNoErr(t, err)

			requireNoErr(t, pap.Modify().Graph().Assign(ua2, []int64{pc1, ua1}))
			requireIsAscendant(t, pap, ua2, pc1, true)
			requireIsAscendant(t, pap, ua2, ua1, true)
		})
	})

	t.Run("Deassign", func(t *testing.T) {
		t.Run("AscNodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			err := pap.Modify().Graph().Deassign(mustID(t, pap, "oa1"), mustIDs(t, pap, "pc1"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("DescNodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			err = pap.Modify().Graph().Deassign(oa1, mustIDs(t, pap, "oa2"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("AssignmentDoesNotExistDoesNothing", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			_, err = pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().Deassign(oa1, mustIDs(t, pap, "oa2")))
		})

		t.Run("DisconnectedNode", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			err = pap.Modify().Graph().Deassign(oa1, []int64{pc1})
			requireErrorAs[*exception.DisconnectedNodeException](t, err)
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			pc2 := createPC(t, pap, "pc2")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1, pc2})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().Deassign(oa1, []int64{pc1}))
			requireContainsID(t, mustAdjacentDesc(t, pap, oa1), pc2)
			requireNotContainsID(t, mustAdjacentDesc(t, pap, oa1), pc1)
			requireNotContainsID(t, mustAdjacentAsc(t, pap, pc1), oa1)
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			requireNoErr(t, err)
			ua3, err := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{pc1})
			requireNoErr(t, err)
			ua4, err := pap.Modify().Graph().CreateUserAttribute("ua4", []int64{ua1, ua2, ua3})
			requireNoErr(t, err)

			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().Deassign(ua4, []int64{ua1}); err != nil {
					return err
				}
				return pap.Modify().Graph().Deassign(ua4, []int64{ua2})
			}))
			err = pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().Deassign(ua4, []int64{ua3}); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			requireIsAscendant(t, pap, ua4, ua1, false)
			requireIsAscendant(t, pap, ua4, ua2, false)
			requireIsAscendant(t, pap, ua4, ua3, true)
		})

		t.Run("OneDescendantIsAlreadyDeassigned", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			requireNoErr(t, err)
			ua3, err := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{ua1, ua2})
			requireNoErr(t, err)

			requireNoErr(t, pap.Modify().Graph().Deassign(ua3, []int64{pc1, ua1}))
			requireNotContainsID(t, mustAdjacentDesc(t, pap, ua3), pc1)
			requireNotContainsID(t, mustAdjacentDesc(t, pap, ua3), ua1)
		})
	})

	t.Run("Associate", func(t *testing.T) {
		t.Run("UANodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			err := pap.Modify().Graph().Associate(mustID(t, pap, "ua1"), mustID(t, pap, "oa1"), accessright.New())
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("TargetNodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			err = pap.Modify().Graph().Associate(ua1, mustID(t, pap, "oa1"), accessright.New())
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("AssignmentExistsDoesNotThrowException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{ua1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().Associate(ua2, ua1, accessright.New()))
		})

		t.Run("UnknownAccessRightException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			requireErrorAs[*exception.UnknownAccessRightException](t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read")))
			requireErrorAs[*exception.UnknownAccessRightException](t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("write")))
			requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("admin:*")))
			requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("resource:*")))
		})

		t.Run("InvalidAssociationException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{ua1})
			requireNoErr(t, err)
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			oa2, err := pap.Modify().Graph().CreateObjectAttribute("oa2", []int64{pc1})
			requireNoErr(t, err)

			requireErrorAs[*exception.InvalidAssociationException](t, pap.Modify().Graph().Associate(ua2, pc1, accessright.New()))
			requireErrorAs[*exception.InvalidAssociationException](t, pap.Modify().Graph().Associate(oa1, oa2, accessright.New()))
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)

			requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
			requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))

			requireAssociationContains(t, mustAssociationsWithSource(t, pap, ua1), ua1, oa1, accessright.New("read"))
			requireAssociationContains(t, mustAssociationsWithTarget(t, pap, oa1), ua1, oa1, accessright.New("read"))
		})

		t.Run("OverwriteSuccess", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Operations().SetResourceAccessRights(accessright.New("read", "write")))
			requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read")))
			requireAssociationContains(t, mustAssociationsWithSource(t, pap, ua1), ua1, oa1, accessright.New("read"))

			requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New("read", "write")))
			requireAssociationContains(t, mustAssociationsWithSource(t, pap, ua1), ua1, oa1, accessright.New("read", "write"))
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			requireNoErr(t, err)
			ua3, err := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{pc1})
			requireNoErr(t, err)
			ua4, err := pap.Modify().Graph().CreateUserAttribute("ua4", []int64{ua1, ua2, ua3})
			requireNoErr(t, err)

			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().Associate(ua4, ua1, accessright.New("*")); err != nil {
					return err
				}
				return pap.Modify().Graph().Associate(ua4, ua2, accessright.New("*"))
			}))
			err = pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().Associate(ua4, ua3, accessright.New("*")); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			associations := mustAssociationsWithSource(t, pap, ua4)
			requireAssociationContains(t, associations, ua4, ua1, accessright.New("*"))
			requireAssociationContains(t, associations, ua4, ua2, accessright.New("*"))
			requireAssociationNotContains(t, associations, ua4, ua3, accessright.New("*"))
		})
	})

	t.Run("Dissociate", func(t *testing.T) {
		t.Run("UANodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			err := pap.Modify().Graph().Dissociate(mustID(t, pap, "ua1"), mustID(t, pap, "oa1"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("TargetNodeDoesNotExistException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			_, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			err = pap.Modify().Graph().Dissociate(ua1, mustID(t, pap, "oa2"))
			requireErrorAs[*exception.NodeDoesNotExistException](t, err)
		})

		t.Run("AssociationDoesNotExistDoesNotThrowException", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().Dissociate(ua1, oa1))
		})

		t.Run("Success", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			oa1, err := pap.Modify().Graph().CreateObjectAttribute("oa1", []int64{pc1})
			requireNoErr(t, err)
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			requireNoErr(t, pap.Modify().Graph().Associate(ua1, oa1, accessright.New()))
			requireNoErr(t, pap.Modify().Graph().Dissociate(ua1, oa1))
			if len(mustAssociationsWithSource(t, pap, ua1)) != 0 {
				t.Fatal("expected no source associations")
			}
			if len(mustAssociationsWithTarget(t, pap, oa1)) != 0 {
				t.Fatal("expected no target associations")
			}
		})

		t.Run("Tx", func(t *testing.T) {
			pap := newGraphModifierPAP(t)
			pc1 := createPC(t, pap, "pc1")
			ua1, err := pap.Modify().Graph().CreateUserAttribute("ua1", []int64{pc1})
			requireNoErr(t, err)
			ua2, err := pap.Modify().Graph().CreateUserAttribute("ua2", []int64{pc1})
			requireNoErr(t, err)
			ua3, err := pap.Modify().Graph().CreateUserAttribute("ua3", []int64{pc1})
			requireNoErr(t, err)
			ua4, err := pap.Modify().Graph().CreateUserAttribute("ua4", []int64{ua1, ua2, ua3})
			requireNoErr(t, err)

			requireNoErr(t, pap.Modify().Graph().Associate(ua4, ua1, accessright.New("*")))
			requireNoErr(t, pap.Modify().Graph().Associate(ua4, ua2, accessright.New("*")))
			requireNoErr(t, pap.Modify().Graph().Associate(ua4, ua3, accessright.New("*")))

			requireNoErr(t, pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().Dissociate(ua4, ua1); err != nil {
					return err
				}
				return pap.Modify().Graph().Dissociate(ua4, ua2)
			}))
			err = pap.RunTx(func(_ *corepap.PAP) error {
				if err := pap.Modify().Graph().Dissociate(ua4, ua3); err != nil {
					return err
				}
				return exception.NewPMException("")
			})
			requireErrorAs[*exception.PMException](t, err)

			associations := mustAssociationsWithSource(t, pap, ua4)
			requireAssociationNotContains(t, associations, ua4, ua1, accessright.New("*"))
			requireAssociationNotContains(t, associations, ua4, ua2, accessright.New("*"))
			requireAssociationContains(t, associations, ua4, ua3, accessright.New("*"))
		})
	})
}

func newGraphModifierPAP(t *testing.T) *coremempap.MemoryPAP {
	t.Helper()
	pap, err := coremempap.New()
	if err != nil {
		t.Fatalf("new memory pap: %v", err)
	}
	pap.WithIDGenerator(util.TestIDGenerator{})
	return pap
}

func createPC(t *testing.T, pap *coremempap.MemoryPAP, name string) int64 {
	t.Helper()
	id, err := pap.Modify().Graph().CreatePolicyClass(name)
	requireNoErr(t, err)
	return id
}

func mustID(t *testing.T, pap *coremempap.MemoryPAP, name string) int64 {
	t.Helper()
	id, err := pap.Query().Graph().GetNodeID(name)
	if err != nil {
		var dne *exception.NodeDoesNotExistException
		if errors.As(err, &dne) {
			return util.ID(name)
		}
		t.Fatalf("get node id %s: %v", name, err)
	}
	return id
}

func mustIDs(t *testing.T, pap *coremempap.MemoryPAP, names ...string) []int64 {
	t.Helper()
	if len(names) == 0 {
		return nil
	}
	ids := make([]int64, 0, len(names))
	for _, name := range names {
		ids = append(ids, mustID(t, pap, name))
	}
	return ids
}

func requireNodeExists(t *testing.T, pap *coremempap.MemoryPAP, name string, want bool) {
	t.Helper()
	got, err := pap.Query().Graph().NodeExistsByName(name)
	requireNoErr(t, err)
	if got != want {
		t.Fatalf("node %s exists=%v, want %v", name, got, want)
	}
}

func mustAdjacentAsc(t *testing.T, pap *coremempap.MemoryPAP, id int64) []int64 {
	t.Helper()
	ids, err := pap.Query().Graph().GetAdjacentAscendants(id)
	requireNoErr(t, err)
	return ids
}

func mustAdjacentDesc(t *testing.T, pap *coremempap.MemoryPAP, id int64) []int64 {
	t.Helper()
	ids, err := pap.Query().Graph().GetAdjacentDescendants(id)
	requireNoErr(t, err)
	return ids
}

func mustAssociationsWithSource(t *testing.T, pap *coremempap.MemoryPAP, id int64) []graph.Association {
	t.Helper()
	associations, err := pap.Query().Graph().GetAssociationsWithSource(id)
	requireNoErr(t, err)
	return associations
}

func mustAssociationsWithTarget(t *testing.T, pap *coremempap.MemoryPAP, id int64) []graph.Association {
	t.Helper()
	associations, err := pap.Query().Graph().GetAssociationsWithTarget(id)
	requireNoErr(t, err)
	return associations
}

func requireContainsID(t *testing.T, ids []int64, want int64) {
	t.Helper()
	if !slices.Contains(ids, want) {
		t.Fatalf("expected %d in %v", want, ids)
	}
}

func requireNotContainsID(t *testing.T, ids []int64, want int64) {
	t.Helper()
	if slices.Contains(ids, want) {
		t.Fatalf("did not expect %d in %v", want, ids)
	}
}

func requireAssociationContains(t *testing.T, associations []graph.Association, source, target int64, arset accessright.AccessRightSet) {
	t.Helper()
	for _, association := range associations {
		if association.Source() == source && association.Target() == target && maps.Equal(association.AccessRightSet(), arset) {
			return
		}
	}
	t.Fatalf("expected association (%d,%d,%v) in %v", source, target, arset, associations)
}

func requireAssociationNotContains(t *testing.T, associations []graph.Association, source, target int64, arset accessright.AccessRightSet) {
	t.Helper()
	for _, association := range associations {
		if association.Source() == source && association.Target() == target && maps.Equal(association.AccessRightSet(), arset) {
			t.Fatalf("did not expect association (%d,%d,%v) in %v", source, target, arset, associations)
		}
	}
}

func requireIsAscendant(t *testing.T, pap *coremempap.MemoryPAP, asc, desc int64, want bool) {
	t.Helper()
	got, err := pap.Query().Graph().IsAscendant(asc, desc)
	requireNoErr(t, err)
	if got != want {
		t.Fatalf("isAscendant(%d,%d)=%v, want %v", asc, desc, got, want)
	}
}

func requireNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func requireErrorAs[T error](t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	pmExceptionType := reflect.TypeOf((*exception.PMException)(nil))
	var zero T
	if reflect.TypeOf(zero) == pmExceptionType {
		return
	}
	var target T
	if !errors.As(err, &target) {
		t.Fatalf("expected %T, got %T: %v", target, err, err)
	}
}

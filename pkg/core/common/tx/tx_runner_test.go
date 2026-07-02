package tx_test

import (
	"testing"

	"github.com/jtejido/ngac/pkg/core/common/exception"
	"github.com/jtejido/ngac/pkg/core/common/tx"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestRunTx(t *testing.T) {
	pap, err := util.NewTestPAP()
	if err != nil {
		t.Fatalf("new test pap: %v", err)
	}

	if _, err := tx.RunTx(pap, func() (struct{}, error) {
		_, err := pap.Modify().Graph().CreatePolicyClass("pc1")
		return struct{}{}, err
	}); err != nil {
		t.Fatalf("run tx create pc1: %v", err)
	}

	exists, err := pap.Query().Graph().NodeExistsByName("pc1")
	if err != nil {
		t.Fatalf("node exists pc1: %v", err)
	}
	if !exists {
		t.Fatal("expected pc1 to exist")
	}

	if _, err := tx.RunTx(pap, func() (struct{}, error) {
		if err := pap.Modify().Graph().DeleteNode(1); err != nil {
			return struct{}{}, err
		}
		if _, err := pap.Modify().Graph().CreatePolicyClass("pc2"); err != nil {
			return struct{}{}, err
		}
		_, err := pap.Modify().Graph().CreatePolicyClass("pc2")
		return struct{}{}, err
	}); err == nil {
		t.Fatal("expected duplicate policy class creation to fail")
	} else {
		if _, ok := err.(*exception.NodeNameExistsException); !ok {
			t.Fatalf("expected NodeNameExistsException, got %T: %v", err, err)
		}
	}

	exists, err = pap.Query().Graph().NodeExistsByName("pc1")
	if err != nil {
		t.Fatalf("node exists pc1 after rollback: %v", err)
	}
	if !exists {
		t.Fatal("expected pc1 to still exist")
	}

	exists, err = pap.Query().Graph().NodeExistsByName("pc2")
	if err != nil {
		t.Fatalf("node exists pc2 after rollback: %v", err)
	}
	if exists {
		t.Fatal("expected pc2 to be rolled back")
	}
}

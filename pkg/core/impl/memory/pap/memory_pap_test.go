package pap_test

import (
	"testing"

	coremempap "github.com/jtejido/ngac/pkg/core/impl/memory/pap"
	memstore "github.com/jtejido/ngac/pkg/core/impl/memory/pap/store"
	"github.com/jtejido/ngac/pkg/core/pap/admin"
	"github.com/jtejido/ngac/pkg/core/util"
)

func TestMemoryPAP(t *testing.T) {
	t.Run("new", func(t *testing.T) {
		pap, err := coremempap.New()
		if err != nil {
			t.Fatalf("New() error = %v", err)
		}

		pap.WithIDGenerator(util.TestIDGenerator{})

		if pap.Store == nil {
			t.Fatal("expected Store to be initialized")
		}
		requireMemoryAdminPolicy(t, pap)
	})

	t.Run("newWithStore", func(t *testing.T) {
		store := memstore.NewMemoryPolicyStore()

		pap, err := coremempap.NewWithStore(store)
		if err != nil {
			t.Fatalf("NewWithStore() error = %v", err)
		}

		pap.WithIDGenerator(util.TestIDGenerator{})

		if pap.Store != store {
			t.Fatal("expected provided store to be retained")
		}
		requireMemoryAdminPolicy(t, pap)
	})
}

func requireMemoryAdminPolicy(t *testing.T, pap *coremempap.MemoryPAP) {
	t.Helper()

	exists, err := pap.Query().Graph().NodeExistsByID(admin.PMAdminPC.NodeID())
	if err != nil {
		t.Fatalf("NodeExistsByID(PMAdminPC) error = %v", err)
	}
	if !exists {
		t.Fatal("expected PM admin policy class to exist")
	}

	exists, err = pap.Query().Graph().NodeExistsByID(admin.PMAdminBaseOA.NodeID())
	if err != nil {
		t.Fatalf("NodeExistsByID(PMAdminBaseOA) error = %v", err)
	}
	if !exists {
		t.Fatal("expected PM admin base OA to exist")
	}
}

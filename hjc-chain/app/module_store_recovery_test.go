package app

import (
	"testing"

	dbm "github.com/cosmos/cosmos-db"
)

// TestGoLevelDBPreservesAllHJCModuleIAVLRootsAfterReopen verifies that every
// persistent HJC module store can see its saved (possibly empty) IAVL root
// after the shared application database is closed and reopened.
func TestGoLevelDBPreservesAllHJCModuleIAVLRootsAfterReopen(t *testing.T) {
	dir := t.TempDir()
	rootKey := []byte("s\x00\x00\x00\x00\x00\x00\x00\x02\x00\x00\x00\x01")
	moduleStores := []string{
		"acc", "bank", "staking", "mint", "distribution", "slashing",
		"gov", "consensus", "upgrade", "feegrant", "evidence", "authz",
	}

	db, err := dbm.NewDB("all-module-store-recovery", dbm.GoLevelDBBackend, dir)
	if err != nil {
		t.Fatalf("open GoLevelDB: %v", err)
	}
	for _, module := range moduleStores {
		fullKey := append([]byte("s/k:"+module+"/"), rootKey...)
		if err := db.Set(fullKey, []byte{}); err != nil {
			_ = db.Close()
			t.Fatalf("persist empty IAVL root for %s: %v", module, err)
		}
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close GoLevelDB: %v", err)
	}

	db, err = dbm.NewDB("all-module-store-recovery", dbm.GoLevelDBBackend, dir)
	if err != nil {
		t.Fatalf("reopen GoLevelDB: %v", err)
	}
	defer db.Close()

	compatDB := withIAVLCompatibleDB(db)
	for _, module := range moduleStores {
		t.Run(module, func(t *testing.T) {
			storeDB := dbm.NewPrefixDB(compatDB, []byte("s/k:"+module+"/"))
			has, err := storeDB.Has(rootKey)
			if err != nil {
				t.Fatalf("check persisted IAVL root: %v", err)
			}
			if !has {
				t.Fatal("persisted empty IAVL root is reported missing")
			}
			value, err := storeDB.Get(rootKey)
			if err != nil {
				t.Fatalf("read persisted IAVL root: %v", err)
			}
			if value == nil || len(value) != 0 {
				t.Fatalf("expected present zero-length IAVL root, got %#v", value)
			}
		})
	}
}

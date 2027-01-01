package app

import (
	"testing"

	dbm "github.com/cosmos/cosmos-db"
)

// TestGoLevelDBPreservesEmptyValuePresence reproduces the exact storage
// primitive used by IAVL's empty-root version marker.
func TestGoLevelDBPreservesEmptyValuePresence(t *testing.T) {
	db, err := dbm.NewDB("empty-root-recovery", dbm.GoLevelDBBackend, t.TempDir())
	if err != nil {
		t.Fatalf("open GoLevelDB: %v", err)
	}
	defer db.Close()

	key := []byte("iavl-empty-root-version-2")
	if err := db.Set(key, []byte{}); err != nil {
		t.Fatalf("persist empty root marker: %v", err)
	}
	if err := db.Sync(); err != nil {
		t.Fatalf("sync empty root marker: %v", err)
	}

	has, err := db.Has(key)
	if err != nil {
		t.Fatalf("check empty root marker: %v", err)
	}
	value, err := db.Get(key)
	if err != nil {
		t.Fatalf("read empty root marker: %v", err)
	}
	t.Logf("empty-root marker: Has=%t, Get-is-nil=%t, Get-length=%d", has, value == nil, len(value))
	if !has {
		t.Fatal("GoLevelDB reports a persisted zero-length value as absent")
	}
	if value == nil {
		t.Fatal("GoLevelDB returned nil for a persisted zero-length value")
	}
}

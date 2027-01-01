package app

import (
	"testing"

	dbm "github.com/cosmos/cosmos-db"
)

// TestGoLevelDBPreservesEmptyIAVLRootAfterReopen verifies that a zero-length
// IAVL root marker remains present and readable through the same prefixed DB
// shape used by Cosmos SDK stores after the database is reopened.
func TestGoLevelDBPreservesEmptyIAVLRootAfterReopen(t *testing.T) {
	dir := t.TempDir()
	const storePrefix = "s/k:feegrant/"
	rootKey := []byte("s\x00\x00\x00\x00\x00\x00\x00\x02\x00\x00\x00\x01")

	db, err := dbm.NewDB("empty-root-recovery", dbm.GoLevelDBBackend, dir)
	if err != nil {
		t.Fatalf("open GoLevelDB: %v", err)
	}
	fullKey := append([]byte(storePrefix), rootKey...)
	if err := db.Set(fullKey, []byte{}); err != nil {
		t.Fatalf("persist empty IAVL root: %v", err)
	}
	// Closing GoLevelDB flushes its pending writes; Sync is not part of the
	// cosmos-db DB interface.
	if err := db.Close(); err != nil {
		t.Fatalf("close GoLevelDB: %v", err)
	}

	db, err = dbm.NewDB("empty-root-recovery", dbm.GoLevelDBBackend, dir)
	if err != nil {
		t.Fatalf("reopen GoLevelDB: %v", err)
	}
	defer db.Close()

	compatDB := withIAVLCompatibleDB(db)
	storeDB := dbm.NewPrefixDB(compatDB, []byte(storePrefix))

	has, err := storeDB.Has(rootKey)
	if err != nil {
		t.Fatalf("check reopened empty IAVL root: %v", err)
	}
	if !has {
		t.Fatal("reopened GoLevelDB reports the persisted empty IAVL root as absent")
	}

	value, err := storeDB.Get(rootKey)
	if err != nil {
		t.Fatalf("read reopened empty IAVL root: %v", err)
	}
	if value == nil {
		t.Fatal("reopened GoLevelDB returned nil for a present empty IAVL root")
	}
	if len(value) != 0 {
		t.Fatalf("empty IAVL root has unexpected value length %d", len(value))
	}
}

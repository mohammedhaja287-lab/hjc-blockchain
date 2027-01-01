package app

import (
	"testing"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
)

func TestHJCStoreKeyListStableOrder(t *testing.T) {
	keys := NewHJCStoreKeys()
	got, err := HJCStoreKeyList(keys)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{
		"acc", "bank", "staking", "mint", "distribution", "slashing",
		"gov", "consensus", "upgrade", "feegrant", "evidence", "authz",
	}
	if len(got) != len(want) {
		t.Fatalf("expected %d keys, got %d", len(want), len(got))
	}
	for i, key := range got {
		if key.Name() != want[i] {
			t.Errorf("key %d: expected %q, got %q", i, want[i], key.Name())
		}
	}
}

func TestHJCStoreKeyListRejectsMissingKey(t *testing.T) {
	keys := NewHJCStoreKeys()
	delete(keys, "bank")
	if _, err := HJCStoreKeyList(keys); err == nil {
		t.Fatal("expected missing bank store key to be rejected")
	}
}

func TestHJCStoreKeyListRejectsNilKey(t *testing.T) {
	keys := NewHJCStoreKeys()
	keys["bank"] = (*storetypes.KVStoreKey)(nil)
	if _, err := HJCStoreKeyList(keys); err == nil {
		t.Fatal("expected nil bank store key to be rejected")
	}
}

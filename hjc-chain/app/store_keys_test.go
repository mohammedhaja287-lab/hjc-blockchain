package app

import "testing"

func TestNewHJCStoreKeys(t *testing.T) {
	keys := NewHJCStoreKeys()
	if len(keys) != 12 {
		t.Fatalf("expected 12 persistent module store keys, got %d", len(keys))
	}

	for name, key := range keys {
		if key == nil {
			t.Fatalf("store key %q is nil", name)
		}
		if got := key.Name(); got != name {
			t.Errorf("store key map entry %q has key name %q", name, got)
		}
	}

	for _, required := range []string{
		"acc", "bank", "staking", "mint", "distribution", "slashing",
		"gov", "consensus", "upgrade", "feegrant", "evidence", "authz",
	} {
		if _, ok := keys[required]; !ok {
			t.Errorf("required module store key %q is missing", required)
		}
	}
}

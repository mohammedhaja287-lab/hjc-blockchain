package app

import (
	"testing"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
)

func TestNewHJCCoreKeepersRejectsMissingStoreKeys(t *testing.T) {
	keys := NewHJCStoreKeys()
	delete(keys, "bank")

	if _, err := NewHJCCoreKeepers(nil, keys, nil); err == nil {
		t.Fatal("expected missing bank store key to be rejected")
	}
}

func TestNewHJCCoreKeepersRejectsNilAuthStoreKey(t *testing.T) {
	keys := NewHJCStoreKeys()
	keys["acc"] = (*storetypes.KVStoreKey)(nil)

	if _, err := NewHJCCoreKeepers(nil, keys, nil); err == nil {
		t.Fatal("expected nil auth store key to be rejected")
	}
}

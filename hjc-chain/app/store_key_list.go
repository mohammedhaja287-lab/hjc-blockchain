package app

import (
	"fmt"

	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
)

// HJCStoreKeyList validates the required HJC store keys and returns them in a
// stable order suitable for BaseApp store mounting.
func HJCStoreKeyList(keys map[string]*storetypes.KVStoreKey) ([]storetypes.StoreKey, error) {
	required := []string{
		"acc", "bank", "staking", "mint", "distribution", "slashing",
		"gov", "consensus", "upgrade", "feegrant", "evidence", "authz",
	}
	result := make([]storetypes.StoreKey, 0, len(required))
	for _, name := range required {
		key, ok := keys[name]
		if !ok || key == nil {
			return nil, fmt.Errorf("required HJC store key %q is missing", name)
		}
		if key.Name() != name {
			return nil, fmt.Errorf("HJC store key %q has unexpected name %q", name, key.Name())
		}
		result = append(result, key)
	}
	return result, nil
}

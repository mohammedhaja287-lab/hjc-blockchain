package app

import (
	"testing"

	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

func TestHJCModuleAccountPermissions(t *testing.T) {
	permissions := HJCModuleAccountPermissions()

	if got := len(permissions); got != 7 {
		t.Fatalf("expected 7 module-account entries, got %d", got)
	}

	if got := permissions[minttypes.ModuleName]; len(got) != 1 || got[0] != authtypes.Minter {
		t.Fatalf("mint module must be the only minter, got %v", got)
	}

	for _, name := range []string{stakingtypes.BondedPoolName, stakingtypes.NotBondedPoolName} {
		got := permissions[name]
		if len(got) != 2 || got[0] != authtypes.Burner || got[1] != authtypes.Staking {
			t.Errorf("staking pool %q has unexpected permissions: %v", name, got)
		}
	}

	if got := permissions[govtypes.ModuleName]; len(got) != 1 || got[0] != authtypes.Burner {
		t.Errorf("governance module has unexpected permissions: %v", got)
	}

	if got := permissions[stakingtypes.KeyRotationFeePoolName]; len(got) != 1 || got[0] != authtypes.Burner {
		t.Errorf("staking key-rotation fee pool has unexpected permissions: %v", got)
	}

	for _, name := range []string{authtypes.FeeCollectorName, distrtypes.ModuleName} {
		if got := permissions[name]; len(got) != 0 {
			t.Errorf("module %q should have no special permissions, got %v", name, got)
		}
	}

	permissions[minttypes.ModuleName][0] = authtypes.Burner
	if fresh := HJCModuleAccountPermissions()[minttypes.ModuleName]; fresh[0] != authtypes.Minter {
		t.Fatal("permission map shares mutable slices between calls")
	}
}

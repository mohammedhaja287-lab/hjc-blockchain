package app

import (
	"testing"

	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
)

func TestHJCBlockedModuleAddresses(t *testing.T) {
	blocked := HJCBlockedModuleAddresses()
	for _, name := range []string{
		authtypes.FeeCollectorName,
		distrtypes.ModuleName,
		minttypes.ModuleName,
	} {
		address := authtypes.NewModuleAddress(name).String()
		if !blocked[address] {
			t.Errorf("module account %q should be blocked from ordinary sends", name)
		}
	}

	govAddress := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	if blocked[govAddress] {
		t.Fatal("governance module account must remain able to receive proposal deposits")
	}
}

package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
)

// This exercises the bank keeper returned by the production core-keeper
// constructor, rather than wrapping a separately constructed test keeper.
func TestNewHJCCoreKeepersEnforcesHJCSupplyCap(t *testing.T) {
	encoding, err := MakeEncodingConfig()
	if err != nil {
		t.Fatalf("make HJC encoding config: %v", err)
	}
	// MakeEncodingConfig registers SDK standard interfaces; this isolated
	// core-keeper test also stores a module account, so register auth account
	// implementations on the same registry used by its codec.
	authtypes.RegisterInterfaces(encoding.InterfaceRegistry)

	keys := NewHJCStoreKeys()
	ctx := testutil.DefaultContextWithKeys(keys, nil, nil)
	core, err := NewHJCCoreKeepers(encoding.Codec, keys, log.NewNopLogger())
	if err != nil {
		t.Fatalf("construct HJC core keepers: %v", err)
	}

	core.AccountKeeper.SetModuleAccount(ctx, authtypes.NewEmptyModuleAccount(minttypes.ModuleName, authtypes.Minter))

	holder := sdk.AccAddress(make([]byte, 20)).String()
	initial := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits-1))
	core.BankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params:   banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{Address: holder, Coins: initial}},
		Supply:   initial,
	})

	if err := core.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1))); err != nil {
		t.Fatalf("core keeper should allow minting exactly to the HJC maximum: %v", err)
	}
	if got := core.BankKeeper.GetSupply(ctx, BaseDenom).Amount; !got.Equal(sdkmath.NewInt(MaxSupplyBaseUnits)) {
		t.Fatalf("supply after exact-cap mint = %s, want %d", got, MaxSupplyBaseUnits)
	}

	err = core.BankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1)))
	if err == nil {
		t.Fatal("core keeper allowed minting above the HJC maximum")
	}
	if got := core.BankKeeper.GetSupply(ctx, BaseDenom).Amount; !got.Equal(sdkmath.NewInt(MaxSupplyBaseUnits)) {
		t.Fatalf("supply changed after rejected mint: got %s, want %d", got, MaxSupplyBaseUnits)
	}
}

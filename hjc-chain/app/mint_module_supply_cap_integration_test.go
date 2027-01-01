package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	mintmodule "github.com/cosmos/cosmos-sdk/x/mint"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
)

// This verifies that the actual x/mint begin-block issuance entry point uses
// the HJC bank keeper returned by NewHJCCoreKeepers. The fixed MintFn is a
// test fixture, not a production inflation or reward policy.
func TestHJCMintModuleBeginBlockRespectsSupplyCap(t *testing.T) {
	encoding, err := MakeEncodingConfig()
	if err != nil {
		t.Fatalf("make HJC encoding config: %v", err)
	}
	authtypes.RegisterInterfaces(encoding.InterfaceRegistry)

	keys := NewHJCStoreKeys()
	ctx := testutil.DefaultContextWithKeys(keys, nil, nil)
	core, err := NewHJCCoreKeepers(encoding.Codec, keys, log.NewNopLogger())
	if err != nil {
		t.Fatalf("construct HJC core keepers: %v", err)
	}

	mintAccount := authtypes.NewEmptyModuleAccount(minttypes.ModuleName, authtypes.Minter)
	core.AccountKeeper.SetModuleAccount(ctx, core.AccountKeeper.NewAccount(ctx, mintAccount).(authtypes.ModuleAccountI))
	feeCollectorAccount := authtypes.NewEmptyModuleAccount(authtypes.FeeCollectorName)
	core.AccountKeeper.SetModuleAccount(ctx, core.AccountKeeper.NewAccount(ctx, feeCollectorAccount).(authtypes.ModuleAccountI))

	mintKeeper := mintkeeper.NewKeeper(
		encoding.Codec,
		runtime.NewKVStoreService(keys[minttypes.StoreKey]),
		nil,
		core.AccountKeeper,
		core.BankKeeper,
		authtypes.FeeCollectorName,
		authtypes.NewModuleAddress("gov").String(),
		mintkeeper.WithMintFn(func(ctx sdk.Context, keeper *mintkeeper.Keeper) error {
			return keeper.MintCoins(ctx, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1)))
		}),
	)

	holder := sdk.AccAddress(make([]byte, 20)).String()
	initial := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits-1))
	core.BankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params:   banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{Address: holder, Coins: initial}},
		Supply:   initial,
	})

	if err := mintmodule.BeginBlocker(ctx, mintKeeper); err != nil {
		t.Fatalf("mint module should allow issuance up to the exact HJC maximum: %v", err)
	}
	if got := core.BankKeeper.GetSupply(ctx, BaseDenom).Amount; !got.Equal(sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits).Amount) {
		t.Fatalf("supply after begin-block issuance = %s, want %d", got, MaxSupplyBaseUnits)
	}

	err = mintmodule.BeginBlocker(ctx, mintKeeper)
	if err == nil {
		t.Fatal("mint module begin blocker allowed issuance above the HJC maximum")
	}
	if got := core.BankKeeper.GetSupply(ctx, BaseDenom).Amount; !got.Equal(sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits).Amount) {
		t.Fatalf("supply changed after rejected begin-block issuance: got %s, want %d", got, MaxSupplyBaseUnits)
	}
}

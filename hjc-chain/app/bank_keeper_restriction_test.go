package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktestutil "github.com/cosmos/cosmos-sdk/x/bank/testutil"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	"go.uber.org/mock/gomock"
)

func TestRestrictedBankKeeperEnforcesHJCSupplyCap(t *testing.T) {
	storeKey := storetypes.NewKVStoreKey(banktypes.StoreKey)
	transientKey := storetypes.NewTransientStoreKey("hjc_bank_test")
	objectStoreKey := storetypes.NewObjectStoreKey(banktypes.ObjectStoreKey)
	testCtx := testutil.DefaultContextWithObjectStore(t, storeKey, transientKey, objectStoreKey)
	ctx := testCtx.Ctx

	encoding := moduletestutil.MakeTestEncodingConfig()
	ctrl := gomock.NewController(t)
	accountKeeper := banktestutil.NewMockAccountKeeper(ctrl)
	accountKeeper.EXPECT().AddressCodec().Return(address.NewBech32Codec("cosmos")).AnyTimes()

	mintAccount := authtypes.NewEmptyModuleAccount(minttypes.ModuleName, authtypes.Minter)
	accountKeeper.EXPECT().GetModuleAccount(ctx, minttypes.ModuleName).Return(mintAccount).AnyTimes()

	bankKeeper := bankkeeper.NewBaseKeeper(
		encoding.Codec,
		runtime.NewKVStoreService(storeKey),
		accountKeeper,
		map[string]bool{},
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
		log.NewNopLogger(),
	).WithObjStoreKey(objectStoreKey)
	bankKeeper = EnforceHJCSupplyCap(bankKeeper)

	holder := sdk.AccAddress(make([]byte, 20)).String()
	initialSupply := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits-1))
	bankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params:   banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{Address: holder, Coins: initialSupply}},
		Supply:   initialSupply,
	})

	if err := bankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1))); err != nil {
		t.Fatalf("mint to the exact HJC maximum should succeed: %v", err)
	}
	if got := bankKeeper.GetSupply(ctx, BaseDenom).Amount; !got.Equal(sdkmath.NewInt(MaxSupplyBaseUnits)) {
		t.Fatalf("supply after exact-cap mint = %s, want %d", got, MaxSupplyBaseUnits)
	}

	err := bankKeeper.MintCoins(ctx, minttypes.ModuleName, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1)))
	if err == nil {
		t.Fatal("mint above the HJC maximum should be rejected by the bank keeper")
	}
	if got := bankKeeper.GetSupply(ctx, BaseDenom).Amount; !got.Equal(sdkmath.NewInt(MaxSupplyBaseUnits)) {
		t.Fatalf("supply changed after rejected mint: got %s, want %d", got, MaxSupplyBaseUnits)
	}
}

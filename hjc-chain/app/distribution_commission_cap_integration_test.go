package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	distrkeeper "github.com/cosmos/cosmos-sdk/x/distribution/keeper"
	distrtestutil "github.com/cosmos/cosmos-sdk/x/distribution/testutil"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// This exercises a real SDK distribution keeper withdrawal against the HJC
// restricted bank keeper. Commission withdrawal must transfer existing uhjc,
// not mint new supply.
func TestHJCValidatorCommissionWithdrawalPreservesSupply(t *testing.T) {
	encoding, err := MakeEncodingConfig()
	require.NoError(t, err)
	authtypes.RegisterInterfaces(encoding.InterfaceRegistry)

	keys := NewHJCStoreKeys()
	ctx := testutil.DefaultContextWithKeys(keys, nil, nil)
	core, err := NewHJCCoreKeepers(encoding.Codec, keys, log.NewNopLogger())
	require.NoError(t, err)

	moduleAccount := authtypes.NewEmptyModuleAccount(
		distrtypes.ModuleName,
		HJCModuleAccountPermissions()[distrtypes.ModuleName]...,
	)
	moduleAccount = core.AccountKeeper.NewAccount(ctx, moduleAccount).(authtypes.ModuleAccountI)
	core.AccountKeeper.SetModuleAccount(ctx, moduleAccount)

	valAddr := sdk.ValAddress([]byte{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	})
	valAccount := authtypes.NewBaseAccountWithAddress(sdk.AccAddress(valAddr))
	core.AccountKeeper.SetAccount(ctx, core.AccountKeeper.NewAccount(ctx, valAccount))

	moduleAddr := core.AccountKeeper.GetModuleAddress(distrtypes.ModuleName)
	initial := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 5))
	core.BankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params:   banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{Address: moduleAddr.String(), Coins: initial}},
		Supply:   initial,
	})

	ctrl := gomock.NewController(t)
	stakingKeeper := distrtestutil.NewMockStakingKeeper(ctrl)
	stakingKeeper.EXPECT().
		ValidatorAddressCodec().
		Return(address.NewBech32Codec(AddressPrefix + "valoper")).
		AnyTimes()

	distributionKeeper := distrkeeper.NewKeeper(
		encoding.Codec,
		runtime.NewKVStoreService(keys[distrtypes.StoreKey]),
		core.AccountKeeper,
		core.BankKeeper,
		stakingKeeper,
		authtypes.FeeCollectorName,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	commission := sdk.DecCoins{
		sdk.NewDecCoinFromDec(BaseDenom, sdkmath.LegacyNewDec(5)),
	}
	require.NoError(t, distributionKeeper.SetValidatorAccumulatedCommission(
		ctx, valAddr, distrtypes.ValidatorAccumulatedCommission{Commission: commission},
	))
	require.NoError(t, distributionKeeper.SetValidatorOutstandingRewards(
		ctx, valAddr, distrtypes.ValidatorOutstandingRewards{Rewards: commission},
	))

	supplyBefore := core.BankKeeper.GetSupply(ctx, BaseDenom).Amount
	withdrawn, err := distributionKeeper.WithdrawValidatorCommission(ctx, valAddr)
	require.NoError(t, err)
	require.Equal(t, initial, withdrawn)
	require.True(t, core.BankKeeper.GetSupply(ctx, BaseDenom).Amount.Equal(supplyBefore))
	require.Equal(t, sdk.NewCoins(), core.BankKeeper.GetAllBalances(ctx, moduleAddr))
	require.Equal(t, initial, core.BankKeeper.GetAllBalances(ctx, sdk.AccAddress(valAddr)))
}

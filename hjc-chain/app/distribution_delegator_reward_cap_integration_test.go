package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec/address"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/testutil"
	simtestutil "github.com/cosmos/cosmos-sdk/testutil/sims"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	distrkeeper "github.com/cosmos/cosmos-sdk/x/distribution/keeper"
	distrtestutil "github.com/cosmos/cosmos-sdk/x/distribution/testutil"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// This exercises the SDK distribution keeper's delegator reward withdrawal
// using the actual HJC restricted bank keeper. Withdrawal must transfer
// existing distribution funds without changing total uhjc supply.
func TestHJCDelegatorRewardWithdrawalPreservesSupply(t *testing.T) {
	encoding, err := MakeEncodingConfig()
	require.NoError(t, err)
	authtypes.RegisterInterfaces(encoding.InterfaceRegistry)

	keys := NewHJCStoreKeys()
	ctx := testutil.DefaultContextWithKeys(keys, nil, nil)
	ctx = ctx.WithBlockHeight(1)
	core, err := NewHJCCoreKeepers(encoding.Codec, keys, log.NewNopLogger())
	require.NoError(t, err)

	moduleAccount := authtypes.NewEmptyModuleAccount(
		distrtypes.ModuleName,
		HJCModuleAccountPermissions()[distrtypes.ModuleName]...,
	)
	core.AccountKeeper.NewAccount(ctx, moduleAccount)
	core.AccountKeeper.SetModuleAccount(ctx, moduleAccount)

	ctrl := gomock.NewController(t)
	stakingKeeper := distrtestutil.NewMockStakingKeeper(ctrl)
	valAddr := sdk.ValAddress([]byte{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	})
	delAddr := sdk.AccAddress([]byte{
		21, 22, 23, 24, 25, 26, 27, 28, 29, 30,
		31, 32, 33, 34, 35, 36, 37, 38, 39, 40,
	})
	valCodec := address.NewBech32Codec(AddressPrefix + "valoper")
	stakingKeeper.EXPECT().ValidatorAddressCodec().Return(valCodec).AnyTimes()

	valOperator, err := valCodec.BytesToString(valAddr)
	require.NoError(t, err)
	pubKeys := simtestutil.CreateTestPubKeys(1)
	validator, err := stakingtypes.NewValidator(valOperator, pubKeys[0], stakingtypes.Description{Moniker: "hjc-test-validator"})
	require.NoError(t, err)
	validator.Tokens = sdkmath.NewInt(100)
	validator.DelegatorShares = sdkmath.LegacyNewDec(100)
	delegation := stakingtypes.NewDelegation(delAddr.String(), valOperator, sdkmath.LegacyNewDec(100))
	stakingKeeper.EXPECT().Validator(gomock.Any(), valAddr).Return(validator, nil).AnyTimes()
	stakingKeeper.EXPECT().Delegation(gomock.Any(), delAddr, valAddr).Return(delegation, nil).AnyTimes()

	distributionKeeper := distrkeeper.NewKeeper(
		encoding.Codec,
		runtime.NewKVStoreService(keys[distrtypes.StoreKey]),
		core.AccountKeeper,
		core.BankKeeper,
		stakingKeeper,
		authtypes.FeeCollectorName,
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
	)

	initial := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 10))
	moduleAddr := core.AccountKeeper.GetModuleAddress(distrtypes.ModuleName)
	core.BankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params:   banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{Address: moduleAddr.String(), Coins: initial}},
		Supply:   initial,
	})
	require.NoError(t, distributionKeeper.FeePool.Set(ctx, distrtypes.InitialFeePool()))
	require.NoError(t, distributionKeeper.Params.Set(ctx, distrtypes.DefaultParams()))

	require.NoError(t, distributionKeeper.Hooks().AfterValidatorCreated(ctx, valAddr))
	require.NoError(t, distributionKeeper.Hooks().AfterDelegationModified(ctx, delAddr, valAddr))

	// Allocate 10 uhjc to the delegator's reward stream in the next block.
	ctx = ctx.WithBlockHeight(2)
	rewards := sdk.DecCoins{sdk.NewDecCoinFromDec(BaseDenom, sdkmath.LegacyNewDec(10))}
	require.NoError(t, distributionKeeper.AllocateTokensToValidator(ctx, validator, rewards))

	supplyBefore := core.BankKeeper.GetSupply(ctx, BaseDenom).Amount
	withdrawn, err := distributionKeeper.WithdrawDelegationRewards(ctx, delAddr, valAddr)
	require.NoError(t, err)
	require.Equal(t, initial, withdrawn)
	require.True(t, core.BankKeeper.GetSupply(ctx, BaseDenom).Amount.Equal(supplyBefore))
	require.Equal(t, sdk.NewCoins(), core.BankKeeper.GetAllBalances(ctx, moduleAddr))
	require.Equal(t, initial, core.BankKeeper.GetAllBalances(ctx, delAddr))
}

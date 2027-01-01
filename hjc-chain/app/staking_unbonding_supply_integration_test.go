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
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/stretchr/testify/require"
)

// A real SDK staking keeper starts and completes an unbonding operation using
// the HJC restricted bank keeper. Moving the unbonded coins back to the
// delegator must not change total uhjc supply.
func TestHJCUnbondingPreservesSupply(t *testing.T) {
	encoding, err := MakeEncodingConfig()
	require.NoError(t, err)
	authtypes.RegisterInterfaces(encoding.InterfaceRegistry)

	keys := NewHJCStoreKeys()
	ctx := testutil.DefaultContextWithKeys(keys, nil, nil)
	core, err := NewHJCCoreKeepers(encoding.Codec, keys, log.NewNopLogger())
	require.NoError(t, err)

	permissions := HJCModuleAccountPermissions()
	for _, name := range []string{
		stakingtypes.BondedPoolName,
		stakingtypes.NotBondedPoolName,
		stakingtypes.KeyRotationFeePoolName,
	} {
		account := authtypes.NewEmptyModuleAccount(name, permissions[name]...)
		core.AccountKeeper.NewAccount(ctx, account)
		core.AccountKeeper.SetModuleAccount(ctx, account)
	}

	stakingKeeper := stakingkeeper.NewKeeper(
		encoding.Codec,
		runtime.NewKVStoreService(keys[stakingtypes.StoreKey]),
		core.AccountKeeper,
		core.BankKeeper,
		authtypes.NewModuleAddress("gov").String(),
		address.NewBech32Codec(AddressPrefix+"valoper"),
		address.NewBech32Codec(AddressPrefix+"valcons"),
	)
	params := stakingtypes.DefaultParams()
	params.BondDenom = BaseDenom
	require.NoError(t, stakingKeeper.SetParams(ctx, params))

	delegator := sdk.AccAddress([]byte{
		21, 22, 23, 24, 25, 26, 27, 28, 29, 30,
		31, 32, 33, 34, 35, 36, 37, 38, 39, 40,
	})

	// CompleteUnbonding transfers the released coins to this account.
	delegatorAccount := authtypes.NewBaseAccountWithAddress(delegator)
	createdDelegator := core.AccountKeeper.NewAccount(ctx, delegatorAccount)
	core.AccountKeeper.SetAccount(ctx, createdDelegator)
	valAddr := sdk.ValAddress([]byte{
		1, 2, 3, 4, 5, 6, 7, 8, 9, 10,
		11, 12, 13, 14, 15, 16, 17, 18, 19, 20,
	})
	valCodec := address.NewBech32Codec(AddressPrefix + "valoper")
	valOperator, err := valCodec.BytesToString(valAddr)
	require.NoError(t, err)
	pubKeys := simtestutil.CreateTestPubKeys(1)
	validator, err := stakingtypes.NewValidator(
		valOperator,
		pubKeys[0],
		stakingtypes.Description{Moniker: "hjc-unbonding-test"},
	)
	require.NoError(t, err)
	validator.Tokens = sdkmath.NewInt(100)
	validator.DelegatorShares = sdkmath.LegacyNewDec(100)
	require.NoError(t, stakingKeeper.SetValidator(ctx, validator))
	require.NoError(t, stakingKeeper.SetDelegation(ctx, stakingtypes.NewDelegation(
		delegator.String(),
		validator.GetOperator(),
		sdkmath.LegacyNewDec(100),
	)))

	notBondedAddr := core.AccountKeeper.GetModuleAddress(stakingtypes.NotBondedPoolName)
	initial := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 100))
	core.BankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params:   banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{Address: notBondedAddr.String(), Coins: initial}},
		Supply:   initial,
	})

	supplyBefore := core.BankKeeper.GetSupply(ctx, BaseDenom).Amount
	completionTime, amount, err := stakingKeeper.Undelegate(
		ctx, delegator, valAddr, sdkmath.LegacyNewDec(50),
	)
	require.NoError(t, err)
	require.True(t, amount.Equal(sdkmath.NewInt(50)))
	require.True(t, core.BankKeeper.GetSupply(ctx, BaseDenom).Amount.Equal(supplyBefore))
	require.Equal(t, initial, core.BankKeeper.GetAllBalances(ctx, notBondedAddr))

	ctx = ctx.WithBlockTime(completionTime)
	completed, err := stakingKeeper.CompleteUnbonding(ctx, delegator, valAddr)
	require.NoError(t, err)
	require.Equal(t, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 50)), completed)
	require.Equal(t, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 50)), core.BankKeeper.GetAllBalances(ctx, delegator))
	require.Equal(t, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 50)), core.BankKeeper.GetAllBalances(ctx, notBondedAddr))
	require.True(t, core.BankKeeper.GetSupply(ctx, BaseDenom).Amount.Equal(supplyBefore))
}

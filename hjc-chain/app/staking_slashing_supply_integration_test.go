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

// This exercises the real SDK staking keeper's current-height slash path with
// the HJC restricted bank keeper. Slashing must burn existing uhjc and reduce
// total supply by exactly the amount removed from the bonded pool.
func TestHJCValidatorSlashingReducesSupply(t *testing.T) {
	encoding, err := MakeEncodingConfig()
	require.NoError(t, err)
	authtypes.RegisterInterfaces(encoding.InterfaceRegistry)

	keys := NewHJCStoreKeys()
	ctx := testutil.DefaultContextWithKeys(keys, nil, nil).WithBlockHeight(10)
	core, err := NewHJCCoreKeepers(encoding.Codec, keys, log.NewNopLogger())
	require.NoError(t, err)

	bondedAccount := authtypes.NewEmptyModuleAccount(
		stakingtypes.BondedPoolName,
		HJCModuleAccountPermissions()[stakingtypes.BondedPoolName]...,
	)
	core.AccountKeeper.NewAccount(ctx, bondedAccount)
	core.AccountKeeper.SetModuleAccount(ctx, bondedAccount)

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
		stakingtypes.Description{Moniker: "hjc-slashing-test"},
	)
	require.NoError(t, err)

	stake := stakingKeeper.TokensFromConsensusPower(ctx, 100)
	validator.Status = stakingtypes.Bonded
	validator.Tokens = stake
	validator.DelegatorShares = sdkmath.LegacyNewDecFromInt(stake)
	require.NoError(t, stakingKeeper.SetValidator(ctx, validator))
	require.NoError(t, stakingKeeper.SetValidatorByConsAddr(ctx, validator))
	require.NoError(t, stakingKeeper.SetValidatorByPowerIndex(ctx, validator))
	require.NoError(t, stakingKeeper.SetLastValidatorPower(ctx, valAddr, 100))

	bondedAddr := core.AccountKeeper.GetModuleAddress(stakingtypes.BondedPoolName)
	initial := sdk.NewCoins(sdk.NewCoin(BaseDenom, stake))
	core.BankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params:   banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{Address: bondedAddr.String(), Coins: initial}},
		Supply:   initial,
	})

	supplyBefore := core.BankKeeper.GetSupply(ctx, BaseDenom).Amount
	burnExpected := stake.QuoRaw(10)
	burned, err := stakingKeeper.Slash(
		ctx,
		sdk.ConsAddress(pubKeys[0].Address()),
		ctx.BlockHeight(),
		100,
		sdkmath.LegacyNewDecWithPrec(10, 2),
	)
	require.NoError(t, err)
	require.True(t, burned.Equal(burnExpected))
	require.True(t, core.BankKeeper.GetSupply(ctx, BaseDenom).Amount.Equal(supplyBefore.Sub(burnExpected)))
	require.Equal(t, sdk.NewCoins(sdk.NewCoin(BaseDenom, stake.Sub(burnExpected))), core.BankKeeper.GetAllBalances(ctx, bondedAddr))

	updatedValidator, err := stakingKeeper.Validator(ctx, valAddr)
	require.NoError(t, err)
	require.True(t, updatedValidator.GetTokens().Equal(stake.Sub(burnExpected)))
}

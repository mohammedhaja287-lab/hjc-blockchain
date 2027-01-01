package app

import (
	"fmt"

	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/runtime"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authcodec "github.com/cosmos/cosmos-sdk/x/auth/codec"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
)

// HJCCoreKeepers contains the account and bank keepers that every HJC app
// module must share. In particular, all minting modules must receive BankKeeper
// from this structure so they cannot bypass the HJC mint restriction.
type HJCCoreKeepers struct {
	AccountKeeper authkeeper.AccountKeeper
	BankKeeper    bankkeeper.BaseKeeper
}

// NewHJCCoreKeepers constructs the SDK account and bank keepers using the HJC
// module-account permissions, blocked addresses, and supply-cap restriction.
// The supplied codec and store keys must belong to the same HJC BaseApp.
func NewHJCCoreKeepers(
	appCodec codec.Codec,
	keys map[string]*storetypes.KVStoreKey,
	logger log.Logger,
) (HJCCoreKeepers, error) {
	if appCodec == nil {
		return HJCCoreKeepers{}, fmt.Errorf("HJC application codec is required")
	}
	if keys == nil || keys[authtypes.StoreKey] == nil || keys[banktypes.StoreKey] == nil {
		return HJCCoreKeepers{}, fmt.Errorf("HJC auth and bank store keys are required")
	}

	govAuthority := authtypes.NewModuleAddress(govtypes.ModuleName).String()
	accountKeeper := authkeeper.NewAccountKeeper(
		appCodec,
		runtime.NewKVStoreService(keys[authtypes.StoreKey]),
		authtypes.ProtoBaseAccount,
		HJCModuleAccountPermissions(),
		authcodec.NewBech32Codec(sdk.Bech32MainPrefix),
		sdk.Bech32MainPrefix,
		govAuthority,
	)

	bankKeeper := bankkeeper.NewBaseKeeper(
		appCodec,
		runtime.NewKVStoreService(keys[banktypes.StoreKey]),
		accountKeeper,
		HJCBlockedModuleAddresses(),
		govAuthority,
		logger,
	)
	bankKeeper = EnforceHJCSupplyCap(bankKeeper)

	return HJCCoreKeepers{
		AccountKeeper: accountKeeper,
		BankKeeper:    bankKeeper,
	}, nil
}

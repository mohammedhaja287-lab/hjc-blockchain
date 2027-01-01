package app

import (
	"fmt"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/server/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	consensuskeeper "github.com/cosmos/cosmos-sdk/x/consensus/keeper"
	consensustypes "github.com/cosmos/cosmos-sdk/x/consensus/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
)

// HJCApp is the current, deliberately partial application foundation. It owns
// one BaseApp, its encoding configuration and store keys, and the shared core
// account/bank and consensus-parameter keepers. It is not launch-ready until
// the remaining SDK modules, lifecycle handlers, services, and daemon are wired.
type HJCApp struct {
	*baseapp.BaseApp
	Encoding              EncodingConfig
	StoreKeys             map[string]*storetypes.KVStoreKey
	AccountKeeper         authkeeper.AccountKeeper
	BankKeeper            bankkeeper.BaseKeeper
	ConsensusParamsKeeper consensuskeeper.Keeper
}

// NewHJCAppFoundation creates a consistent BaseApp + core-keeper foundation.
// ConfigureSDKAddressPrefixes must be called before this function. All modules
// must use the BankKeeper returned here, especially any module that can mint.
func NewHJCAppFoundation(
	logger log.Logger,
	db dbm.DB,
	appOpts types.AppOptions,
	baseAppOptions ...func(*baseapp.BaseApp),
) (*HJCApp, error) {
	baseApp, encoding, keys, err := newHJCBaseAppWithEncoding(
		logger, db, appOpts, baseAppOptions...,
	)
	if err != nil {
		return nil, err
	}

	core, err := NewHJCCoreKeepers(encoding.Codec, keys, logger)
	if err != nil {
		return nil, fmt.Errorf("construct HJC core keepers: %w", err)
	}

	consensusKeeper := consensuskeeper.NewKeeper(
		encoding.Codec,
		runtime.NewKVStoreService(keys[consensustypes.StoreKey]),
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
		runtime.EventService{},
	)
	baseApp.SetParamStore(consensusKeeper.ParamsStore)

	return &HJCApp{
		BaseApp:               baseApp,
		Encoding:              encoding,
		StoreKeys:             keys,
		AccountKeeper:         core.AccountKeeper,
		BankKeeper:            core.BankKeeper,
		ConsensusParamsKeeper: consensusKeeper,
	}, nil
}

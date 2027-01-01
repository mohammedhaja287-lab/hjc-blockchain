package app

import (
	"fmt"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/server/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
)

// HJCApp is the current, deliberately partial application foundation. It owns
// one BaseApp, its encoding configuration and store keys, and the shared core
// account/bank keepers. It is not launch-ready until the remaining SDK modules,
// lifecycle handlers, services, and daemon are wired.
type HJCApp struct {
	BaseApp       *baseapp.BaseApp
	Encoding      EncodingConfig
	StoreKeys     map[string]*storetypes.KVStoreKey
	AccountKeeper authkeeper.AccountKeeper
	BankKeeper    bankkeeper.BaseKeeper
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

	return &HJCApp{
		BaseApp:       baseApp,
		Encoding:      encoding,
		StoreKeys:     keys,
		AccountKeeper: core.AccountKeeper,
		BankKeeper:    core.BankKeeper,
	}, nil
}

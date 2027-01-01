package app

import (
	"fmt"

	dbm "github.com/cosmos/cosmos-db"
	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/baseapp/blockexec"
	"github.com/cosmos/cosmos-sdk/server/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/version"
)

// NewHJCBaseApp creates the HJC BaseApp and mounts its persistent KV stores.
//
// This is the consensus-engine application foundation only. It deliberately
// does not claim to be a complete chain: keepers, module manager, message
// services, ante/post handlers, genesis lifecycle, and supply-cap enforcement
// must be wired before a node can safely launch.
//
// ConfigureSDKAddressPrefixes must have been called before this constructor.
func NewHJCBaseApp(
	logger log.Logger,
	db dbm.DB,
	appOpts types.AppOptions,
	baseAppOptions ...func(*baseapp.BaseApp),
) (*baseapp.BaseApp, error) {
	encoding, err := MakeEncodingConfig()
	if err != nil {
		return nil, fmt.Errorf("create HJC encoding config: %w", err)
	}

	keys := NewHJCStoreKeys()
	storeKeys, err := HJCStoreKeyList(keys)
	if err != nil {
		return nil, fmt.Errorf("validate HJC store keys: %w", err)
	}

	baseApp := baseapp.NewBaseApp(
		ChainName,
		logger,
		db,
		encoding.TxConfig.TxDecoder(),
		baseAppOptions...,
	)
	baseApp.SetVersion(version.Version)
	baseApp.SetInterfaceRegistry(encoding.InterfaceRegistry)
	baseApp.SetTxEncoder(encoding.TxConfig.TxEncoder())

	blockexec.Apply(
		baseApp,
		appOpts,
		storeKeys,
		encoding.TxConfig.TxDecoder(),
		func(storetypes.MultiStore) string { return BaseDenom },
	)

	if err := baseApp.RegisterStreamingServices(appOpts, keys); err != nil {
		return nil, fmt.Errorf("register HJC streaming services: %w", err)
	}

	_ = sdk.DefaultBondDenom // HJC uses BaseDenom explicitly above.
	return baseApp, nil
}

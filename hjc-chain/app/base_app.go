package app

import (
	"fmt"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/baseapp/blockexec"
	"github.com/cosmos/cosmos-sdk/server/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/version"
)

// NewHJCBaseApp creates only the HJC BaseApp and mounts its persistent KV
// stores. Use NewHJCAppFoundation when account and bank keepers are required.
func NewHJCBaseApp(
	logger log.Logger,
	db dbm.DB,
	appOpts types.AppOptions,
	baseAppOptions ...func(*baseapp.BaseApp),
) (*baseapp.BaseApp, error) {
	baseApp, _, _, err := newHJCBaseAppWithEncoding(
		logger, db, appOpts, baseAppOptions...,
	)
	if err != nil {
		return nil, err
	}
	return baseApp, nil
}

// newHJCBaseAppWithEncoding builds the BaseApp and returns the shared encoding
// configuration and store keys required by keeper construction.
func newHJCBaseAppWithEncoding(
	logger log.Logger,
	db dbm.DB,
	appOpts types.AppOptions,
	baseAppOptions ...func(*baseapp.BaseApp),
) (*baseapp.BaseApp, EncodingConfig, map[string]*storetypes.KVStoreKey, error) {
	encoding, err := MakeEncodingConfig()
	if err != nil {
		return nil, EncodingConfig{}, nil, fmt.Errorf("create HJC encoding config: %w", err)
	}

	keys := NewHJCStoreKeys()
	storeKeys, err := HJCStoreKeyList(keys)
	if err != nil {
		return nil, EncodingConfig{}, nil, fmt.Errorf("validate HJC store keys: %w", err)
	}

	// Keep IAVL's fast-node migration disabled until HJC has a dedicated,
	// restart-tested migration procedure. This avoids changing store layout
	// during initial validator startup.
	baseAppOptions = append(baseAppOptions, baseapp.SetIAVLDisableFastNode(true))
	// IAVL uses present zero-length values to represent empty roots. Repair
	// GoLevelDB's empty-value Has/Get semantics before the multistore wraps it
	// in per-store prefix databases.
	db = withIAVLCompatibleDB(db)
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
		return nil, EncodingConfig{}, nil, fmt.Errorf("register HJC streaming services: %w", err)
	}

	// Mount every persistent module KV store before the BaseApp is returned.
	// blockexec.Apply configures transaction execution; it does not mount stores.
	baseApp.MountKVStores(keys)

	return baseApp, encoding, keys, nil
}

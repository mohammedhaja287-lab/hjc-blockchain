package app

import (
	"fmt"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/server/types"
)

// NewHJCApp constructs the complete in-process HJC SDK application: BaseApp,
// shared core keepers, module keepers, AppModules, service registration, module
// lifecycle handlers, and the HJC genesis supply guard.
//
// ConfigureSDKAddressPrefixes must be called before this constructor. The
// caller controls loading the latest committed version so tests and export
// workflows can construct an unloaded application when required.
func NewHJCApp(
	logger log.Logger,
	db dbm.DB,
	appOpts types.AppOptions,
	homePath string,
	skipUpgradeHeights map[int64]bool,
	baseAppOptions ...func(*baseapp.BaseApp),
) (*HJCApp, error) {
	if logger == nil {
		return nil, fmt.Errorf("HJC logger is required")
	}
	if db == nil {
		return nil, fmt.Errorf("HJC database is required")
	}
	if appOpts == nil {
		return nil, fmt.Errorf("HJC application options are required")
	}
	if homePath == "" {
		return nil, fmt.Errorf("HJC node home path is required")
	}

	hjcApp, err := NewHJCAppFoundation(logger, db, appOpts, baseAppOptions...)
	if err != nil {
		return nil, err
	}
	if err := hjcApp.InitializeHJCModuleKeepers(homePath, skipUpgradeHeights); err != nil {
		return nil, fmt.Errorf("initialize HJC module keepers: %w", err)
	}
	if err := hjcApp.InitializeHJCModules(); err != nil {
		return nil, fmt.Errorf("initialize HJC modules and lifecycle: %w", err)
	}

	return hjcApp, nil
}

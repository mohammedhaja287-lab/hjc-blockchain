package app

import (
	"encoding/json"
	"fmt"

	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	"github.com/cosmos/cosmos-sdk/x/staking"
)

// DefaultGenesis returns the default genesis state for every registered HJC
// module. It is used by the daemon's init command.
func (app *HJCApp) DefaultGenesis() map[string]json.RawMessage {
	return app.BasicModuleManager.DefaultGenesis(app.Encoding.Codec)
}

// ExportAppStateAndValidators exports the module genesis state and validator
// set from the current committed application state.
func (app *HJCApp) ExportAppStateAndValidators(
	forZeroHeight bool,
	jailAllowedAddrs []string,
	modulesToExport []string,
) (servertypes.ExportedApp, error) {
	if app == nil || app.ModuleManager == nil {
		return servertypes.ExportedApp{}, ErrHJCModulesNotInitialized
	}
	if err := validateHJCModuleManager(app.ModuleManager); err != nil {
		return servertypes.ExportedApp{}, fmt.Errorf("HJC export module validation failed: %w", err)
	}
	ctx := app.NewContextLegacy(true, cmtproto.Header{Height: app.LastBlockHeight()})
	height := app.LastBlockHeight() + 1
	if forZeroHeight {
		return servertypes.ExportedApp{}, ErrHJCZeroHeightExportUnsupported
	}
	genesisState, err := app.ModuleManager.ExportGenesisForModules(ctx, app.Encoding.Codec, modulesToExport)
	if err != nil {
		return servertypes.ExportedApp{}, err
	}
	appState, err := json.MarshalIndent(genesisState, "", "  ")
	if err != nil {
		return servertypes.ExportedApp{}, err
	}
	validators, err := staking.WriteValidators(ctx, app.StakingKeeper)
	if err != nil {
		return servertypes.ExportedApp{}, err
	}
	return servertypes.ExportedApp{
		AppState:        appState,
		Validators:      validators,
		Height:          height,
		ConsensusParams: app.GetConsensusParams(ctx),
	}, nil
}

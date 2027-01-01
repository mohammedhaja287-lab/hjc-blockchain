package app

import (
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	sdk "github.com/cosmos/cosmos-sdk/types"
)

// InitializeHJCModuleManager installs module services and all BaseApp lifecycle
// handlers. The supplied modules must be the complete set constructed with the
// HJC keepers, including modules that can mint or otherwise change supply.
func (app *HJCApp) InitializeHJCModuleManager(modules ...module.AppModule) error {
	if app == nil || app.BaseApp == nil {
		return fmt.Errorf("HJC BaseApp foundation is required")
	}
	if app.ModuleManager != nil {
		return fmt.Errorf("HJC module manager is already initialized")
	}
	if app.StakingKeeper == nil || app.UpgradeKeeper == nil {
		return fmt.Errorf("initialize HJC module keepers before the module manager")
	}
	if app.Encoding.Codec == nil || app.Encoding.InterfaceRegistry == nil {
		return fmt.Errorf("HJC encoding configuration is incomplete")
	}

	manager, err := NewHJCModuleManager(modules...)
	if err != nil {
		return err
	}

	basicManager := module.NewBasicManagerFromManager(manager, nil)
	basicManager.RegisterLegacyAminoCodec(app.Encoding.LegacyAmino)
	basicManager.RegisterInterfaces(app.Encoding.InterfaceRegistry)

	configurator := module.NewConfigurator(
		app.Encoding.Codec,
		app.MsgServiceRouter(),
		app.GRPCQueryRouter(),
	)
	if err := ConfigureHJCModuleManager(manager, configurator); err != nil {
		return err
	}

	app.ModuleManager = manager
	app.BasicModuleManager = basicManager
	app.Configurator = configurator

	// Install the guarded initializer before the application can accept genesis.
	app.SetInitChainer(NewHJCInitChainer(app.Encoding.Codec, manager, app.UpgradeKeeper))
	app.SetPreBlocker(app.PreBlocker)
	app.SetBeginBlocker(app.BeginBlocker)
	app.SetEndBlocker(app.EndBlocker)

	return nil
}

// PreBlocker executes the SDK module manager's pre-block lifecycle.
func (app *HJCApp) PreBlocker(ctx sdk.Context, _ *abci.RequestFinalizeBlock) (*sdk.ResponsePreBlock, error) {
	if app.ModuleManager == nil {
		return nil, fmt.Errorf("HJC module manager is not initialized")
	}
	return app.ModuleManager.PreBlock(ctx)
}

// BeginBlocker executes the SDK module manager's begin-block lifecycle.
func (app *HJCApp) BeginBlocker(ctx sdk.Context) (sdk.BeginBlock, error) {
	if app.ModuleManager == nil {
		return sdk.BeginBlock{}, fmt.Errorf("HJC module manager is not initialized")
	}
	return app.ModuleManager.BeginBlock(ctx)
}

// EndBlocker executes the SDK module manager's end-block lifecycle.
func (app *HJCApp) EndBlocker(ctx sdk.Context) (sdk.EndBlock, error) {
	if app.ModuleManager == nil {
		return sdk.EndBlock{}, fmt.Errorf("HJC module manager is not initialized")
	}
	return app.ModuleManager.EndBlock(ctx)
}

package app

import (
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/x/auth/ante"
	"github.com/cosmos/cosmos-sdk/x/auth/posthandler"
	"github.com/cosmos/cosmos-sdk/x/genutil"
	genutiltypes "github.com/cosmos/cosmos-sdk/x/genutil/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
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

	basicManager := module.NewBasicManagerFromManager(manager, map[string]module.AppModuleBasic{
		genutil.AppModuleBasic{}.Name(): genutil.NewAppModuleBasic(genutiltypes.DefaultMessageValidator),
		minttypes.ModuleName:             HJCMintAppModuleBasic{},
	})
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

	anteHandler, err := ante.NewAnteHandler(ante.HandlerOptions{
		AccountKeeper:   app.AccountKeeper,
		BankKeeper:      app.BankKeeper,
		SignModeHandler: app.Encoding.TxConfig.SignModeHandler(),
		FeegrantKeeper:  app.FeeGrantKeeper,
		SigGasConsumer:  ante.DefaultSigVerificationGasConsumer,
	})
	if err != nil {
		return fmt.Errorf("construct HJC ante handler: %w", err)
	}
	app.SetAnteHandler(anteHandler)

	postHandler, err := posthandler.NewPostHandler(posthandler.HandlerOptions{})
	if err != nil {
		return fmt.Errorf("construct HJC post handler: %w", err)
	}
	app.SetPostHandler(postHandler)

	return nil
}

// PreBlocker executes the SDK module manager's pre-block lifecycle.
func (app *HJCApp) PreBlocker(ctx sdk.Context, _ *abci.RequestFinalizeBlock) (*sdk.ResponsePreBlock, error) {
	if err := validateHJCModuleManager(app.ModuleManager); err != nil {
		return nil, fmt.Errorf("HJC PreBlock module validation failed: %w", err)
	}
	return app.ModuleManager.PreBlock(ctx)
}

// BeginBlocker executes the SDK module manager's begin-block lifecycle.
func (app *HJCApp) BeginBlocker(ctx sdk.Context) (sdk.BeginBlock, error) {
	if err := validateHJCModuleManager(app.ModuleManager); err != nil {
		return sdk.BeginBlock{}, fmt.Errorf("HJC BeginBlock module validation failed: %w", err)
	}
	return app.ModuleManager.BeginBlock(ctx)
}

// EndBlocker executes the SDK module manager's end-block lifecycle.
func (app *HJCApp) EndBlocker(ctx sdk.Context) (sdk.EndBlock, error) {
	if err := validateHJCModuleManager(app.ModuleManager); err != nil {
		return sdk.EndBlock{}, fmt.Errorf("HJC EndBlock module validation failed: %w", err)
	}
	return app.ModuleManager.EndBlock(ctx)
}

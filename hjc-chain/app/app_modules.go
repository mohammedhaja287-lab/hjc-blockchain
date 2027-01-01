package app

import (
	"fmt"

	"github.com/cosmos/cosmos-sdk/types/module"
	"github.com/cosmos/cosmos-sdk/x/auth"
	authsims "github.com/cosmos/cosmos-sdk/x/auth/simulation"
	"github.com/cosmos/cosmos-sdk/x/auth/vesting"
	"github.com/cosmos/cosmos-sdk/x/authz"
	authzmodule "github.com/cosmos/cosmos-sdk/x/authz/module"
	"github.com/cosmos/cosmos-sdk/x/bank"
	"github.com/cosmos/cosmos-sdk/x/consensus"
	"github.com/cosmos/cosmos-sdk/x/distribution"
	"github.com/cosmos/cosmos-sdk/x/evidence"
	"github.com/cosmos/cosmos-sdk/x/feegrant"
	feegrantmodule "github.com/cosmos/cosmos-sdk/x/feegrant/module"
	"github.com/cosmos/cosmos-sdk/x/genutil"
	"github.com/cosmos/cosmos-sdk/x/genutil/types"
	"github.com/cosmos/cosmos-sdk/x/gov"
	"github.com/cosmos/cosmos-sdk/x/mint"
	"github.com/cosmos/cosmos-sdk/x/slashing"
	"github.com/cosmos/cosmos-sdk/x/staking"
	"github.com/cosmos/cosmos-sdk/x/upgrade"
)

// InitializeHJCModules constructs the SDK AppModules using the keepers owned by
// this HJCApp and then installs their services and BaseApp lifecycle handlers.
// InitializeHJCModuleKeepers must have completed successfully first.
func (app *HJCApp) InitializeHJCModules() error {
	if app == nil || app.BaseApp == nil {
		return fmt.Errorf("HJC BaseApp foundation is required")
	}
	if app.ModuleManager != nil {
		return fmt.Errorf("HJC modules are already initialized")
	}
	if app.StakingKeeper == nil || app.UpgradeKeeper == nil ||
		app.MintKeeper == nil || app.DistributionKeeper == nil ||
		app.SlashingKeeper == nil || app.GovKeeper == nil ||
		app.EvidenceKeeper == nil || app.FeeGrantKeeper == nil ||
		app.AuthzKeeper == nil {
		return fmt.Errorf("initialize all HJC module keepers before constructing modules")
	}
	if app.Encoding.Codec == nil || app.Encoding.TxConfig == nil {
		return fmt.Errorf("HJC encoding configuration is incomplete")
	}

	modules := []module.AppModule{
		genutil.NewAppModule(app.AccountKeeper, app.StakingKeeper, app, app.Encoding.TxConfig),
		auth.NewAppModule(app.Encoding.Codec, app.AccountKeeper, authsims.RandomGenesisAccounts),
		vesting.NewAppModule(app.AccountKeeper, app.BankKeeper),
		bank.NewAppModule(app.Encoding.Codec, app.BankKeeper, app.AccountKeeper),
		feegrantmodule.NewAppModule(app.Encoding.Codec, app.AccountKeeper, app.BankKeeper, app.FeeGrantKeeper, app.Encoding.InterfaceRegistry),
		gov.NewAppModule(app.Encoding.Codec, &app.GovKeeper, app.AccountKeeper, app.BankKeeper),
		mint.NewAppModule(app.Encoding.Codec, app.MintKeeper, app.AccountKeeper, nil),
		slashing.NewAppModule(app.Encoding.Codec, app.SlashingKeeper, app.AccountKeeper, app.BankKeeper, app.StakingKeeper, app.Encoding.InterfaceRegistry),
		distribution.NewAppModule(app.Encoding.Codec, app.DistributionKeeper, app.AccountKeeper, app.BankKeeper, app.StakingKeeper),
		staking.NewAppModule(app.Encoding.Codec, app.StakingKeeper, app.AccountKeeper, app.BankKeeper),
		upgrade.NewAppModule(app.UpgradeKeeper, app.AccountKeeper.AddressCodec()),
		evidence.NewAppModule(app.EvidenceKeeper),
		authzmodule.NewAppModule(app.Encoding.Codec, app.AuthzKeeper, app.AccountKeeper, app.BankKeeper, app.Encoding.InterfaceRegistry),
		consensus.NewAppModule(app.Encoding.Codec, app.ConsensusParamsKeeper),
	}

	// genutil's basic module validates genesis transactions with this validator.
	// Keep the SDK's default validator rather than accepting arbitrary messages.
	_ = types.DefaultMessageValidator
	return app.InitializeHJCModuleManager(modules...)
}

// Name returns the BaseApp name and satisfies server application naming APIs.
func (app *HJCApp) Name() string {
	if app == nil || app.BaseApp == nil {
		return ChainName
	}
	return app.BaseApp.Name()
}

// Configurator returns the module service configurator after initialization.
func (app *HJCApp) Configurator() module.Configurator {
	if app == nil {
		return nil
	}
	return app.Configurator
}

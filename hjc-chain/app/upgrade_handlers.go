package app

import (
	"context"
	"fmt"
	"strings"

	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// HJCUpgradeHandlerRegistrar is the small SDK keeper surface needed to
// register and inspect release-specific HJC upgrade handlers.
type HJCUpgradeHandlerRegistrar interface {
	SetUpgradeHandler(string, upgradetypes.UpgradeHandler)
	HasHandler(string) bool
}

// RegisterHJCUpgradeHandler validates an explicitly approved upgrade plan name
// and handler before registering it with the SDK UpgradeKeeper. The plan name
// must exactly match the on-chain x/upgrade plan name. Do not register handlers
// for speculative names: the SDK intentionally rejects a new binary that has
// a handler for a plan that is not due yet.
func RegisterHJCUpgradeHandler(
	keeper HJCUpgradeHandlerRegistrar,
	name string,
	handler upgradetypes.UpgradeHandler,
) error {
	if keeper == nil {
		return fmt.Errorf("HJC upgrade handler registrar is required")
	}
	if name == "" || strings.TrimSpace(name) != name {
		return fmt.Errorf("HJC upgrade plan name must be non-empty and contain no surrounding whitespace")
	}
	if handler == nil {
		return fmt.Errorf("HJC upgrade handler for plan %q is required", name)
	}
	if keeper.HasHandler(name) {
		return fmt.Errorf("HJC upgrade handler for plan %q is already registered", name)
	}

	keeper.SetUpgradeHandler(name, handler)
	if !keeper.HasHandler(name) {
		return fmt.Errorf("HJC upgrade handler for plan %q was not registered", name)
	}
	return nil
}

// NewHJCModuleMigrationHandler creates the standard SDK module migration
// handler. Register the returned handler only under the exact, approved plan
// name in the release binary intended to execute that plan. Add reviewed
// application-specific state changes in a plan-specific wrapper when needed.
func NewHJCModuleMigrationHandler(
	manager *module.Manager,
	configurator module.Configurator,
) upgradetypes.UpgradeHandler {
	return func(ctx context.Context, _ upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
		if manager == nil {
			return nil, fmt.Errorf("HJC module manager is required for migrations")
		}
		if configurator == nil {
			return nil, fmt.Errorf("HJC module configurator is required for migrations")
		}
		if err := validateHJCModuleManager(manager); err != nil {
			return nil, fmt.Errorf("HJC migration module validation failed: %w", err)
		}
		if fromVM == nil {
			return nil, fmt.Errorf("HJC source module version map is required")
		}
		return manager.RunMigrations(ctx, configurator, fromVM)
	}
}

// RegisterHJCUpgradeHandler registers a release-specific handler on the
// application's SDK UpgradeKeeper.
func (app *HJCApp) RegisterHJCUpgradeHandler(name string, handler upgradetypes.UpgradeHandler) error {
	if app == nil || app.UpgradeKeeper == nil {
		return fmt.Errorf("HJC UpgradeKeeper must be initialized before registering upgrade handlers")
	}
	return RegisterHJCUpgradeHandler(app.UpgradeKeeper, name, handler)
}

// RegisterGuardedHJCUpgradeHandler registers a release-specific SDK migration
// handler that always checks the live uhjc supply through this app's BankKeeper.
// The caller must provide the exact approved on-chain plan name; this method
// deliberately does not invent or schedule an upgrade plan.
func (app *HJCApp) RegisterGuardedHJCUpgradeHandler(
	name string,
	additionalInvariants ...HJCPostMigrationInvariant,
) error {
	if app == nil || app.UpgradeKeeper == nil {
		return fmt.Errorf("HJC UpgradeKeeper must be initialized before registering upgrade handlers")
	}
	if app.ModuleManager == nil || app.Configurator == nil || app.bankSupplyReader == nil ||
		app.nativeStakingKeeper == nil {
		return fmt.Errorf("HJC module manager and configurator must be initialized before registering guarded migrations")
	}
	invariants := make([]HJCPostMigrationInvariant, 0, len(additionalInvariants)+2)
	invariants = append(invariants, NewHJCBankSupplyInvariant(app.bankSupplyReader))
	invariants = append(invariants, NewHJCNativeDenomInvariant(app.nativeStakingKeeper, app.nativeMintKeeper))
	invariants = append(invariants, additionalInvariants...)
	handler := NewHJCGuardedModuleMigrationHandler(app.ModuleManager, app.Configurator, invariants...)
	return RegisterHJCUpgradeHandler(app.UpgradeKeeper, name, handler)
}

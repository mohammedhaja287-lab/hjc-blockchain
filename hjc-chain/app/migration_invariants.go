package app

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// HJCPostMigrationInvariant checks application-specific state after the SDK
// module migrations have completed. Production handlers must provide a check
// that reads consensus state (including the bank keeper's uhjc supply).
type HJCPostMigrationInvariant func(context.Context, module.VersionMap) error

// ValidateHJCSupplyInvariant rejects negative or over-cap uhjc supply.
// The caller must pass the actual post-migration bank supply, not a cached
// pre-upgrade value.
func ValidateHJCSupplyInvariant(supply sdkmath.Int) error {
	if !supply.IsNil() && supply.IsNegative() {
		return fmt.Errorf("invalid negative HJC supply after migration: %s", supply)
	}
	if supply.IsNil() {
		return fmt.Errorf("HJC supply after migration is unavailable")
	}
	maximum := sdkmath.NewInt(MaxSupplyBaseUnits)
	if supply.GT(maximum) {
		return fmt.Errorf("HJC supply after migration %s uhjc exceeds maximum %s uhjc", supply, maximum)
	}
	return nil
}

// NewHJCGuardedModuleMigrationHandler runs the SDK migrations, verifies that
// the resulting version map exactly matches the versions declared by this
// binary's module manager, and then runs every required application invariant.
// It deliberately refuses to run without at least one post-migration check.
// The release-specific handler must supply a check that reads actual bank
// supply and calls ValidateHJCSupplyInvariant.
func NewHJCGuardedModuleMigrationHandler(
	manager *module.Manager,
	configurator module.Configurator,
	invariants ...HJCPostMigrationInvariant,
) upgradetypes.UpgradeHandler {
	migrate := NewHJCModuleMigrationHandler(manager, configurator)
	return func(ctx context.Context, plan upgradetypes.Plan, fromVM module.VersionMap) (module.VersionMap, error) {
		if manager == nil {\n\t\t\treturn nil, fmt.Errorf("HJC module manager is required for migrations")\n\t\t}\n\t\tif len(invariants) == 0 {
			return nil, fmt.Errorf("at least one HJC post-migration invariant is required")
		}
		for i, invariant := range invariants {\n\t\t\tif invariant == nil {\n\t\t\t\treturn nil, fmt.Errorf("HJC post-migration invariant %d is nil", i)\n\t\t\t}\n\t\t}\n\t\tif fromVM == nil {
			return nil, fmt.Errorf("HJC source module version map is required")
		}
		toVM, err := migrate(ctx, plan, fromVM)
		if err != nil {
			return nil, fmt.Errorf("run HJC module migrations: %w", err)
		}
		expected := manager.GetVersionMap()
		if len(toVM) != len(expected) {
			return nil, fmt.Errorf("HJC migration version map has %d modules; expected %d", len(toVM), len(expected))
		}
		for name, version := range expected {
			if actual, ok := toVM[name]; !ok || actual != version {
				return nil, fmt.Errorf("HJC migration version mismatch for module %q: got %d (present=%t), expected %d", name, actual, ok, version)
			}
		}
		for i, invariant := range invariants {
			if invariant == nil {
				return nil, fmt.Errorf("HJC post-migration invariant %d is nil", i)
			}
			if err := invariant(ctx, toVM); err != nil {
				return nil, fmt.Errorf("HJC post-migration invariant %d failed: %w", i, err)
			}
		}
		return toVM, nil
	}
}

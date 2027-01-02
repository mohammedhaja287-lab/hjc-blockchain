package app

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// HJCPostMigrationInvariant checks application-specific state after the SDK
// module migrations have completed. Production handlers must provide a check
// that reads consensus state (including the bank keeper's uhjc supply).
type HJCPostMigrationInvariant func(context.Context, module.VersionMap) error

type HJCBankSupplyReader interface {
	GetSupply(context.Context, string) sdk.Coin
}

// NewHJCBankSupplyInvariant reads the live uhjc supply from the supplied bank
// keeper after module migrations. It never accepts a caller-provided or cached
// supply value.
func NewHJCBankSupplyInvariant(bankKeeper HJCBankSupplyReader) HJCPostMigrationInvariant {
	return func(ctx context.Context, _ module.VersionMap) error {
		if bankKeeper == nil {
			return fmt.Errorf("HJC bank keeper is required for the post-migration supply invariant")
		}
		supply := bankKeeper.GetSupply(ctx, BaseDenom)
		if supply.Denom != BaseDenom {
			return fmt.Errorf("HJC bank keeper returned supply denom %q; expected %q", supply.Denom, BaseDenom)
		}
		return ValidateHJCSupplyInvariant(supply.Amount)
	}
}

// NewHJCNativeDenomInvariant checks the live staking and mint parameters
// after migrations. It prevents an upgrade from changing HJC's native denom or
// removing the SDK mint module's secondary supply ceiling.
func NewHJCNativeDenomInvariant(
	stakingKeeper *stakingkeeper.Keeper,
	mintKeeper mintkeeper.Keeper,
) HJCPostMigrationInvariant {
	return func(ctx context.Context, _ module.VersionMap) error {
		if stakingKeeper == nil {
			return fmt.Errorf("HJC staking keeper is required for the native denomination invariant")
		}
		stakingParams, err := stakingKeeper.GetParams(ctx)
		if err != nil {
			return fmt.Errorf("read HJC staking parameters after migration: %w", err)
		}
		if stakingParams.BondDenom != BaseDenom {
			return fmt.Errorf("HJC staking bond denomination after migration is %q; expected %q", stakingParams.BondDenom, BaseDenom)
		}

		mintParams, err := mintKeeper.Params.Get(ctx)
		if err != nil {
			return fmt.Errorf("read HJC mint parameters after migration: %w", err)
		}
		if mintParams.MintDenom != BaseDenom {
			return fmt.Errorf("HJC mint denomination after migration is %q; expected %q", mintParams.MintDenom, BaseDenom)
		}
		maximum := sdkmath.NewInt(MaxSupplyBaseUnits)
		if mintParams.MaxSupply.IsNil() || !mintParams.MaxSupply.Equal(maximum) {
			return fmt.Errorf("HJC mint maximum supply after migration must remain %s uhjc", maximum)
		}
		return nil
	}
}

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

// validateHJCSourceModuleVersionMap rejects removed/unknown module entries and
// source versions newer than this binary before the SDK migration runner executes.
func validateHJCSourceModuleVersionMap(manager *module.Manager, fromVM module.VersionMap) error {
	if manager == nil {
		return fmt.Errorf("HJC module manager is required for source version validation")
	}
	if fromVM == nil {
		return fmt.Errorf("HJC source module version map is required")
	}
	current := manager.GetVersionMap()
	for name, sourceVersion := range fromVM {
		currentVersion, ok := current[name]
		if !ok {
			return fmt.Errorf("unknown HJC source module version entry %q", name)
		}
		if sourceVersion > currentVersion {
			return fmt.Errorf("HJC source module %q version %d is newer than this binary's version %d", name, sourceVersion, currentVersion)
		}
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
		if manager == nil {
			return nil, fmt.Errorf("HJC module manager is required for migrations")
		}
		if len(invariants) == 0 {
			return nil, fmt.Errorf("at least one HJC post-migration invariant is required")
		}
		for i, invariant := range invariants {
			if invariant == nil {
				return nil, fmt.Errorf("HJC post-migration invariant %d is nil", i)
			}
		}
		if err := validateHJCSourceModuleVersionMap(manager, fromVM); err != nil {
			return nil, fmt.Errorf("HJC migration source version validation failed: %w", err)
		}
		if err := validateHJCModuleManager(manager); err != nil {
			return nil, fmt.Errorf("HJC guarded migration module validation failed: %w", err)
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
			if err := invariant(ctx, toVM); err != nil {
				return nil, fmt.Errorf("HJC post-migration invariant %d failed: %w", i, err)
			}
		}
		return toVM, nil
	}
}

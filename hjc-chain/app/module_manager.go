package app

import (
	"fmt"

	"github.com/cosmos/cosmos-sdk/types/module"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	vestingtypes "github.com/cosmos/cosmos-sdk/x/auth/vesting/types"
	authztypes "github.com/cosmos/cosmos-sdk/x/authz"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	consensusparamtypes "github.com/cosmos/cosmos-sdk/x/consensus/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	evidencetypes "github.com/cosmos/cosmos-sdk/x/evidence/types"
	"github.com/cosmos/cosmos-sdk/x/feegrant"
	genutiltypes "github.com/cosmos/cosmos-sdk/x/genutil/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// HJCModuleManagerOrder returns the canonical module lifecycle order for the
// SDK modules included in the HJC application. The caller must construct a
// module.Manager containing every module in these lists before applying them.
type HJCModuleManagerOrder struct {
	PreBlockers   []string
	BeginBlockers []string
	EndBlockers   []string
	InitGenesis   []string
	ExportGenesis []string
}

// DefaultHJCModuleManagerOrder returns fresh slices so callers cannot mutate
// shared application ordering.
func DefaultHJCModuleManagerOrder() HJCModuleManagerOrder {
	return HJCModuleManagerOrder{
		PreBlockers: []string{
			upgradetypes.ModuleName,
			authtypes.ModuleName,
		},
		BeginBlockers: []string{
			minttypes.ModuleName,
			distrtypes.ModuleName,
			slashingtypes.ModuleName,
			evidencetypes.ModuleName,
			stakingtypes.ModuleName,
			genutiltypes.ModuleName,
			authztypes.ModuleName,
		},
		EndBlockers: []string{
			banktypes.ModuleName,
			govtypes.ModuleName,
			stakingtypes.ModuleName,
			genutiltypes.ModuleName,
			feegrant.ModuleName,
		},
		InitGenesis: []string{
			authtypes.ModuleName,
			banktypes.ModuleName,
			distrtypes.ModuleName,
			stakingtypes.ModuleName,
			slashingtypes.ModuleName,
			govtypes.ModuleName,
			minttypes.ModuleName,
			genutiltypes.ModuleName,
			evidencetypes.ModuleName,
			authztypes.ModuleName,
			feegrant.ModuleName,
			upgradetypes.ModuleName,
			vestingtypes.ModuleName,
			consensusparamtypes.ModuleName,
		},
		ExportGenesis: []string{
			consensusparamtypes.ModuleName,
			authtypes.ModuleName,
			banktypes.ModuleName,
			distrtypes.ModuleName,
			stakingtypes.ModuleName,
			slashingtypes.ModuleName,
			govtypes.ModuleName,
			minttypes.ModuleName,
			genutiltypes.ModuleName,
			evidencetypes.ModuleName,
			authztypes.ModuleName,
			feegrant.ModuleName,
			upgradetypes.ModuleName,
			vestingtypes.ModuleName,
		},
	}
}

var requiredHJCModules = []string{
	authtypes.ModuleName,
	banktypes.ModuleName,
	distrtypes.ModuleName,
	stakingtypes.ModuleName,
	slashingtypes.ModuleName,
	govtypes.ModuleName,
	minttypes.ModuleName,
	genutiltypes.ModuleName,
	evidencetypes.ModuleName,
	authztypes.ModuleName,
	feegrant.ModuleName,
	upgradetypes.ModuleName,
	vestingtypes.ModuleName,
	consensusparamtypes.ModuleName,
}

// validateHJCModuleNames enforces an explicit allowlist. Adding a custom SDK
// module requires a deliberate review of its bank keeper and supply paths.
func validateHJCModuleNames(names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("HJC SDK modules are required")
	}

	allowed := make(map[string]bool, len(requiredHJCModules))
	for _, name := range requiredHJCModules {
		allowed[name] = true
	}

	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if name == "" {
			return fmt.Errorf("HJC SDK module name cannot be empty")
		}
		if seen[name] {
			return fmt.Errorf("duplicate HJC SDK module %q", name)
		}
		seen[name] = true
		if !allowed[name] {
			return fmt.Errorf("unapproved HJC SDK module %q; review its supply paths before adding it", name)
		}
	}

	var missing []string
	for _, name := range requiredHJCModules {
		if !seen[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) != 0 {
		return fmt.Errorf("HJC SDK module set is incomplete; missing: %v", missing)
	}
	return nil
}

// NewHJCModuleManager constructs the module manager only when it contains
// exactly the reviewed standard HJC SDK module set. Additional modules are
// rejected until their keeper wiring and supply paths have been audited.
func NewHJCModuleManager(modules ...module.AppModule) (*module.Manager, error) {
	names := make([]string, 0, len(modules))
	for _, mod := range modules {
		if mod == nil {
			return nil, fmt.Errorf("HJC SDK module cannot be nil")
		}
		names = append(names, mod.Name())
	}
	if err := validateHJCModuleNames(names); err != nil {
		return nil, err
	}

	manager := module.NewManager(modules...)
	if err := validateHJCModuleImplementations(manager.Modules); err != nil {
		return nil, err
	}
	order := DefaultHJCModuleManagerOrder()
	manager.SetOrderPreBlockers(order.PreBlockers...)
	manager.SetOrderBeginBlockers(order.BeginBlockers...)
	manager.SetOrderEndBlockers(order.EndBlockers...)
	manager.SetOrderInitGenesis(order.InitGenesis...)
	manager.SetOrderExportGenesis(order.ExportGenesis...)
	return manager, nil
}

// validateHJCModuleManager rechecks the public SDK module map immediately before
// consensus lifecycle or migration execution. The SDK exposes Manager.Modules,
// so construction-time validation alone is not sufficient.
func validateHJCModuleManager(manager *module.Manager) error {
	if manager == nil {
		return fmt.Errorf("HJC module manager is required")
	}
	if err := validateHJCModuleImplementations(manager.Modules); err != nil {
		return fmt.Errorf("invalid HJC module manager: %w", err)
	}

	expected := DefaultHJCModuleManagerOrder()
	orders := []struct {
		name     string
		actual   []string
		expected []string
	}{
		{name: "pre-block", actual: manager.OrderPreBlockers, expected: expected.PreBlockers},
		{name: "begin-block", actual: manager.OrderBeginBlockers, expected: expected.BeginBlockers},
		{name: "end-block", actual: manager.OrderEndBlockers, expected: expected.EndBlockers},
		{name: "init-genesis", actual: manager.OrderInitGenesis, expected: expected.InitGenesis},
		{name: "export-genesis", actual: manager.OrderExportGenesis, expected: expected.ExportGenesis},
	}
	for _, order := range orders {
		if !equalHJCModuleOrder(order.actual, order.expected) {
			return fmt.Errorf("HJC %s module order was modified: got %v, expected %v", order.name, order.actual, order.expected)
		}
	}
	if len(manager.OrderMigrations) != 0 {
		return fmt.Errorf("HJC migration module order must remain the SDK default until a release-specific order is reviewed")
	}
	// PrepareCheckStaters and Precommiters are not installed by HJC's BaseApp
	// lifecycle, so their SDK-initialized order fields are not consensus hooks
	// used by this application and are intentionally not constrained here.
	return nil
}

func equalHJCModuleOrder(actual, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	for i := range expected {
		if actual[i] != expected[i] {
			return false
		}
	}
	return true
}

// ConfigureHJCModuleManager applies the canonical HJC lifecycle order and
// registers module services with the supplied configurator. It deliberately
// does not construct modules or keepers; those must be wired by HJCApp.
func ConfigureHJCModuleManager(manager *module.Manager, configurator module.Configurator) error {
	if err := validateHJCModuleManager(manager); err != nil {
		return err
	}
	if configurator == nil {
		return fmt.Errorf("HJC module configurator is required")
	}
	if err := manager.RegisterServices(configurator); err != nil {
		return fmt.Errorf("register HJC module services: %w", err)
	}
	return nil
}

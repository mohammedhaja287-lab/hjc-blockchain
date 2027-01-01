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

// ConfigureHJCModuleManager applies the canonical HJC lifecycle order and
// registers module services with the supplied configurator. It deliberately
// does not construct modules or keepers; those must be wired by HJCApp.
func ConfigureHJCModuleManager(manager *module.Manager, configurator module.Configurator) error {
	if manager == nil {
		return fmt.Errorf("HJC module manager is required")
	}
	if configurator == nil {
		return fmt.Errorf("HJC module configurator is required")
	}

	order := DefaultHJCModuleManagerOrder()
	manager.SetOrderPreBlockers(order.PreBlockers...)
	manager.SetOrderBeginBlockers(order.BeginBlockers...)
	manager.SetOrderEndBlockers(order.EndBlockers...)
	manager.SetOrderInitGenesis(order.InitGenesis...)
	manager.SetOrderExportGenesis(order.ExportGenesis...)

	if err := manager.RegisterServices(configurator); err != nil {
		return fmt.Errorf("register HJC module services: %w", err)
	}
	return nil
}

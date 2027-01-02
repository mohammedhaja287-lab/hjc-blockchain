package app

import (
	"context"
	"encoding/json"
	"fmt"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
)

// HJCGenesisModuleManager is the subset of module.Manager needed to initialize
// module genesis. It keeps the HJC genesis guard independently testable.
type HJCGenesisModuleManager interface {
	GetVersionMap() module.VersionMap
	InitGenesis(sdk.Context, codec.JSONCodec, map[string]json.RawMessage) (*abci.ResponseInitChain, error)
}

// HJCUpgradeVersionKeeper stores the module consensus versions for upgrades.
type HJCUpgradeVersionKeeper interface {
	SetModuleVersionMap(context.Context, module.VersionMap) error
}

// NewHJCInitChainer builds the HJC InitChainer. It validates the bank genesis
// supply before writing the module version map or allowing any module to
// initialize. The full application constructor must install this function with
// BaseApp.SetInitChainer.
func NewHJCInitChainer(
	appCodec codec.Codec,
	modules HJCGenesisModuleManager,
	upgradeKeeper HJCUpgradeVersionKeeper,
) func(sdk.Context, *abci.RequestInitChain) (*abci.ResponseInitChain, error) {
	return func(ctx sdk.Context, req *abci.RequestInitChain) (*abci.ResponseInitChain, error) {
		if req == nil {
			return nil, fmt.Errorf("HJC init chain request is required")
		}
		if modules == nil || upgradeKeeper == nil {
			return nil, fmt.Errorf("HJC genesis initialization dependencies are required")
		}
		if manager, ok := modules.(*module.Manager); ok {
			if err := validateHJCModuleManager(manager); err != nil {
				return nil, fmt.Errorf("HJC InitGenesis module validation failed: %w", err)
			}
		}

		var genesisState map[string]json.RawMessage
		if err := json.Unmarshal(req.AppStateBytes, &genesisState); err != nil {
			return nil, fmt.Errorf("decode HJC application genesis: %w", err)
		}
		if appCodec == nil {
			return nil, fmt.Errorf("HJC application codec is required")
		}
		if err := ValidateAppGenesisState(genesisState, appCodec); err != nil {
			return nil, fmt.Errorf("HJC genesis validation failed: %w", err)
		}
		if err := EnsureHJCDenomMetadata(genesisState); err != nil {
			return nil, fmt.Errorf("HJC denomination metadata validation failed: %w", err)
		}
		if err := upgradeKeeper.SetModuleVersionMap(ctx, modules.GetVersionMap()); err != nil {
			return nil, fmt.Errorf("set HJC module version map: %w", err)
		}
		return modules.InitGenesis(ctx, appCodec, genesisState)
	}
}

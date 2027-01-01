package app

import (
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// HJCModuleAccountPermissions returns the standard module-account permissions
// used by the HJC SDK application. Each call returns fresh slices so callers
// cannot mutate a shared global permission map.
func HJCModuleAccountPermissions() map[string][]string {
	return map[string][]string{
		authtypes.FeeCollectorName:           nil,
		distrtypes.ModuleName:                nil,
		minttypes.ModuleName:                 {authtypes.Minter},
		stakingtypes.BondedPoolName:          {authtypes.Burner, authtypes.Staking},
		stakingtypes.NotBondedPoolName:       {authtypes.Burner, authtypes.Staking},
		stakingtypes.KeyRotationFeePoolName:  {authtypes.Burner},
		govtypes.ModuleName:                  {authtypes.Burner},
	}
}

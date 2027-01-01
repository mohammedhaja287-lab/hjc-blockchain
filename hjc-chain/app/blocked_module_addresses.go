package app

import (
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
)

// HJCBlockedModuleAddresses returns module-account addresses that ordinary
// bank sends must not target. Governance is intentionally unblocked so it can
// receive deposits for proposals, matching the Cosmos SDK reference app.
func HJCBlockedModuleAddresses() map[string]bool {
	blocked := make(map[string]bool)
	for moduleName := range HJCModuleAccountPermissions() {
		blocked[authtypes.NewModuleAddress(moduleName).String()] = true
	}
	delete(blocked, authtypes.NewModuleAddress(govtypes.ModuleName).String())
	return blocked
}

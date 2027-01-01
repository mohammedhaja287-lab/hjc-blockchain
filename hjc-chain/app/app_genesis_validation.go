package app

import (
	"encoding/json"
	"fmt"

	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// ValidateAppGenesisState checks bank genesis before the SDK module manager
// initializes module state. HJC's InitChainer must call this before
// ModuleManager.InitGenesis; defining this helper alone does not activate it.
func ValidateAppGenesisState(appState map[string]json.RawMessage) error {
	rawBankGenesis, ok := appState[banktypes.ModuleName]
	if !ok {
		return fmt.Errorf("missing %s module genesis state", banktypes.ModuleName)
	}

	var bankGenesis banktypes.GenesisState
	if err := json.Unmarshal(rawBankGenesis, &bankGenesis); err != nil {
		return fmt.Errorf("decode %s module genesis: %w", banktypes.ModuleName, err)
	}

	return ValidateBankGenesisSupply(bankGenesis)
}

package app

import (
	"bytes"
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

// EnsureHJCDenomMetadata inserts the canonical HJC denomination metadata into
// bank genesis. Conflicting or duplicate uhjc metadata is rejected rather than
// silently overwritten, keeping the native denomination deterministic.
func EnsureHJCDenomMetadata(appState map[string]json.RawMessage) error {
	rawBankGenesis, ok := appState[banktypes.ModuleName]
	if !ok {
		return fmt.Errorf("missing %s module genesis state", banktypes.ModuleName)
	}

	var bankGenesis banktypes.GenesisState
	if err := json.Unmarshal(rawBankGenesis, &bankGenesis); err != nil {
		return fmt.Errorf("decode %s module genesis: %w", banktypes.ModuleName, err)
	}

	expected := HJCDenomMetadata()
	if err := expected.Validate(); err != nil {
		return fmt.Errorf("invalid canonical HJC denomination metadata: %w", err)
	}

	found := false
	for _, metadata := range bankGenesis.DenomMetadata {
		if metadata.Base != BaseDenom {
			continue
		}
		if found {
			return fmt.Errorf("duplicate %s denomination metadata in bank genesis", BaseDenom)
		}
		found = true

		actualJSON, err := json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("marshal existing %s denomination metadata: %w", BaseDenom, err)
		}
		expectedJSON, err := json.Marshal(expected)
		if err != nil {
			return fmt.Errorf("marshal canonical HJC denomination metadata: %w", err)
		}
		if !bytes.Equal(actualJSON, expectedJSON) {
			return fmt.Errorf("conflicting %s denomination metadata in bank genesis", BaseDenom)
		}
	}

	if !found {
		bankGenesis.DenomMetadata = append(bankGenesis.DenomMetadata, expected)
	}

	updatedBankGenesis, err := json.Marshal(bankGenesis)
	if err != nil {
		return fmt.Errorf("encode bank genesis with HJC denomination metadata: %w", err)
	}
	appState[banktypes.ModuleName] = updatedBankGenesis
	return nil
}

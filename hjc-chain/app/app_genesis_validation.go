package app

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/cosmos/cosmos-sdk/codec"
	sdkmath "cosmossdk.io/math"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// ValidateAppGenesisState validates HJC's native denomination and bank supply
// before any SDK module is allowed to initialize.
func ValidateAppGenesisState(appState map[string]json.RawMessage, appCodec codec.JSONCodec) error {
	rawBankGenesis, ok := appState[banktypes.ModuleName]
	if !ok {
		return fmt.Errorf("missing %s module genesis state", banktypes.ModuleName)
	}
	var bankGenesis banktypes.GenesisState
	if err := json.Unmarshal(rawBankGenesis, &bankGenesis); err != nil {
		return fmt.Errorf("decode %s module genesis: %w", banktypes.ModuleName, err)
	}
	if err := ValidateBankGenesisSupply(bankGenesis); err != nil {
		return err
	}

	rawStakingGenesis, ok := appState[stakingtypes.ModuleName]
	if !ok {
		return fmt.Errorf("missing %s module genesis state", stakingtypes.ModuleName)
	}
	var stakingGenesis stakingtypes.GenesisState
	if err := appCodec.UnmarshalJSON(rawStakingGenesis, &stakingGenesis); err != nil {
		return fmt.Errorf("decode %s module genesis: %w", stakingtypes.ModuleName, err)
	}
	if stakingGenesis.Params.BondDenom != BaseDenom {
		return fmt.Errorf("invalid staking bond denomination %q: HJC requires %q", stakingGenesis.Params.BondDenom, BaseDenom)
	}

	rawMintGenesis, ok := appState[minttypes.ModuleName]
	if !ok {
		return fmt.Errorf("missing %s module genesis state", minttypes.ModuleName)
	}
	var mintGenesis minttypes.GenesisState
	if err := appCodec.UnmarshalJSON(rawMintGenesis, &mintGenesis); err != nil {
		return fmt.Errorf("decode %s module genesis: %w", minttypes.ModuleName, err)
	}
	if mintGenesis.Params.MintDenom != BaseDenom {
		return fmt.Errorf("invalid mint denomination %q: HJC requires %q", mintGenesis.Params.MintDenom, BaseDenom)
	}
	maximum := sdkmath.NewInt(MaxSupplyBaseUnits)
	if mintGenesis.Params.MaxSupply.IsNil() || !mintGenesis.Params.MaxSupply.Equal(maximum) {
		return fmt.Errorf("invalid mint maximum supply: HJC requires exactly %s uhjc", maximum)
	}
	return nil
}

// EnsureHJCDenomMetadata inserts canonical HJC metadata and rejects conflicts.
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

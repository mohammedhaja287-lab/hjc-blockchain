package app

import (
	"encoding/json"
	"strings"
	"testing"

	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

func defaultHJCGenesisState(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	bankGenesis := banktypes.DefaultGenesisState()
	stakingGenesis := stakingtypes.DefaultGenesisState()
	stakingGenesis.Params.BondDenom = BaseDenom
	mintGenesis := minttypes.DefaultGenesisState()
	mintGenesis.Params.MintDenom = BaseDenom
	state := map[string]json.RawMessage{}
	for name, value := range map[string]any{
		banktypes.ModuleName:    bankGenesis,
		stakingtypes.ModuleName: stakingGenesis,
		minttypes.ModuleName:    mintGenesis,
	} {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal %s genesis: %v", name, err)
		}
		state[name] = raw
	}
	return state
}

func TestValidateAppGenesisState(t *testing.T) {
	if err := ValidateAppGenesisState(defaultHJCGenesisState(t)); err != nil {
		t.Fatalf("valid HJC app genesis rejected: %v", err)
	}
}

func TestValidateAppGenesisStateRejectsWrongStakingBondDenom(t *testing.T) {
	state := defaultHJCGenesisState(t)
	genesis := stakingtypes.DefaultGenesisState()
	genesis.Params.BondDenom = "stake"
	state[stakingtypes.ModuleName], _ = json.Marshal(genesis)
	err := ValidateAppGenesisState(state)
	if err == nil || !strings.Contains(err.Error(), "staking bond denomination") {
		t.Fatalf("expected wrong staking denomination rejection, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsWrongMintDenom(t *testing.T) {
	state := defaultHJCGenesisState(t)
	genesis := minttypes.DefaultGenesisState()
	genesis.Params.MintDenom = "stake"
	state[minttypes.ModuleName], _ = json.Marshal(genesis)
	err := ValidateAppGenesisState(state)
	if err == nil || !strings.Contains(err.Error(), "mint denomination") {
		t.Fatalf("expected wrong mint denomination rejection, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMissingBankGenesis(t *testing.T) {
	err := ValidateAppGenesisState(map[string]json.RawMessage{})
	if err == nil || !strings.Contains(err.Error(), "missing bank module genesis state") {
		t.Fatalf("expected missing bank genesis error, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMalformedBankGenesis(t *testing.T) {
	state := defaultHJCGenesisState(t)
	state[banktypes.ModuleName] = json.RawMessage(`{"balances":`)
	err := ValidateAppGenesisState(state)
	if err == nil || !strings.Contains(err.Error(), "decode bank module genesis") {
		t.Fatalf("expected bank genesis decode error, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMissingStakingGenesis(t *testing.T) {
	state := defaultHJCGenesisState(t)
	delete(state, stakingtypes.ModuleName)
	err := ValidateAppGenesisState(state)
	if err == nil || !strings.Contains(err.Error(), "missing staking module genesis state") {
		t.Fatalf("expected missing staking genesis rejection, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMissingMintGenesis(t *testing.T) {
	state := defaultHJCGenesisState(t)
	delete(state, minttypes.ModuleName)
	err := ValidateAppGenesisState(state)
	if err == nil || !strings.Contains(err.Error(), "missing mint module genesis state") {
		t.Fatalf("expected missing mint genesis rejection, got %v", err)
	}
}

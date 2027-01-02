package app

import (
	"encoding/json"
	"strings"
	"testing"

	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

func testAppJSONCodec() codec.JSONCodec {
	return codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
}

func marshalTestStakingGenesis(t *testing.T, genesis *stakingtypes.GenesisState) json.RawMessage {
	t.Helper()
	raw, err := testAppJSONCodec().MarshalJSON(genesis)
	if err != nil {
		t.Fatalf("marshal staking genesis: %v", err)
	}
	return raw
}

func marshalTestMintGenesis(t *testing.T, genesis *minttypes.GenesisState) json.RawMessage {
	t.Helper()
	raw, err := testAppJSONCodec().MarshalJSON(genesis)
	if err != nil {
		t.Fatalf("marshal mint genesis: %v", err)
	}
	return raw
}

func defaultHJCGenesisState(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	bankGenesis := banktypes.DefaultGenesisState()
	stakingGenesis := stakingtypes.DefaultGenesisState()
	stakingGenesis.Params.BondDenom = BaseDenom
	mintGenesis := minttypes.DefaultGenesisState()
	mintGenesis.Params.MintDenom = BaseDenom
	mintGenesis.Params.MaxSupply = sdkmath.NewInt(MaxSupplyBaseUnits)
	state := map[string]json.RawMessage{}
	for name, value := range map[string]any{banktypes.ModuleName: bankGenesis} {
		raw, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal %s genesis: %v", name, err)
		}
		state[name] = raw
	}
	state[minttypes.ModuleName] = marshalTestMintGenesis(t, mintGenesis)
	state[stakingtypes.ModuleName] = marshalTestStakingGenesis(t, stakingGenesis)
	return state
}

func TestValidateAppGenesisState(t *testing.T) {
	if err := ValidateAppGenesisState(defaultHJCGenesisState(t), testAppJSONCodec()); err != nil {
		t.Fatalf("valid HJC app genesis rejected: %v", err)
	}
}

func TestValidateAppGenesisStateRejectsWrongStakingBondDenom(t *testing.T) {
	state := defaultHJCGenesisState(t)
	genesis := stakingtypes.DefaultGenesisState()
	genesis.Params.BondDenom = "stake"
	state[stakingtypes.ModuleName] = marshalTestStakingGenesis(t, genesis)
	err := ValidateAppGenesisState(state, testAppJSONCodec())
	if err == nil || !strings.Contains(err.Error(), "staking bond denomination") {
		t.Fatalf("expected wrong staking denomination rejection, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsWrongMintDenom(t *testing.T) {
	state := defaultHJCGenesisState(t)
	genesis := minttypes.DefaultGenesisState()
	genesis.Params.MintDenom = "stake"
	state[minttypes.ModuleName] = marshalTestMintGenesis(t, genesis)
	err := ValidateAppGenesisState(state, testAppJSONCodec())
	if err == nil || !strings.Contains(err.Error(), "mint denomination") {
		t.Fatalf("expected wrong mint denomination rejection, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMissingBankGenesis(t *testing.T) {
	err := ValidateAppGenesisState(map[string]json.RawMessage{}, testAppJSONCodec())
	if err == nil || !strings.Contains(err.Error(), "missing bank module genesis state") {
		t.Fatalf("expected missing bank genesis error, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMalformedBankGenesis(t *testing.T) {
	state := defaultHJCGenesisState(t)
	state[banktypes.ModuleName] = json.RawMessage(`{"balances":`)
	err := ValidateAppGenesisState(state, testAppJSONCodec())
	if err == nil || !strings.Contains(err.Error(), "decode bank module genesis") {
		t.Fatalf("expected bank genesis decode error, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMissingStakingGenesis(t *testing.T) {
	state := defaultHJCGenesisState(t)
	delete(state, stakingtypes.ModuleName)
	err := ValidateAppGenesisState(state, testAppJSONCodec())
	if err == nil || !strings.Contains(err.Error(), "missing staking module genesis state") {
		t.Fatalf("expected missing staking genesis rejection, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMissingMintGenesis(t *testing.T) {
	state := defaultHJCGenesisState(t)
	delete(state, minttypes.ModuleName)
	err := ValidateAppGenesisState(state, testAppJSONCodec())
	if err == nil || !strings.Contains(err.Error(), "missing mint module genesis state") {
		t.Fatalf("expected missing mint genesis rejection, got %v", err)
	}
}


func TestValidateAppGenesisStateRejectsUnboundedMintSupply(t *testing.T) {
	state := defaultHJCGenesisState(t)
	genesis := minttypes.DefaultGenesisState()
	genesis.Params.MintDenom = BaseDenom
	genesis.Params.MaxSupply = sdkmath.ZeroInt()
	state[minttypes.ModuleName] = marshalTestMintGenesis(t, genesis)
	err := ValidateAppGenesisState(state, testAppJSONCodec())
	if err == nil || !strings.Contains(err.Error(), "mint maximum supply") {
		t.Fatalf("expected unlimited mint supply to be rejected, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMintSupplyAboveHJCMaximum(t *testing.T) {
	state := defaultHJCGenesisState(t)
	genesis := minttypes.DefaultGenesisState()
	genesis.Params.MintDenom = BaseDenom
	genesis.Params.MaxSupply = sdkmath.NewInt(MaxSupplyBaseUnits + 1)
	state[minttypes.ModuleName] = marshalTestMintGenesis(t, genesis)
	err := ValidateAppGenesisState(state, testAppJSONCodec())
	if err == nil || !strings.Contains(err.Error(), "mint maximum supply") {
		t.Fatalf("expected excessive mint maximum supply to be rejected, got %v", err)
	}
}

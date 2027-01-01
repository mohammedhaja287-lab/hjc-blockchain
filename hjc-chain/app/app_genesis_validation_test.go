package app

import (
	"encoding/json"
	"strings"
	"testing"

	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

func TestValidateAppGenesisState(t *testing.T) {
	bankGenesis := banktypes.DefaultGenesisState()
	rawBankGenesis, err := json.Marshal(bankGenesis)
	if err != nil {
		t.Fatalf("marshal default bank genesis: %v", err)
	}

	if err := ValidateAppGenesisState(map[string]json.RawMessage{
		banktypes.ModuleName: rawBankGenesis,
	}); err != nil {
		t.Fatalf("valid default app genesis rejected: %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMissingBankGenesis(t *testing.T) {
	err := ValidateAppGenesisState(map[string]json.RawMessage{})
	if err == nil || !strings.Contains(err.Error(), "missing bank module genesis state") {
		t.Fatalf("expected missing bank genesis error, got %v", err)
	}
}

func TestValidateAppGenesisStateRejectsMalformedBankGenesis(t *testing.T) {
	err := ValidateAppGenesisState(map[string]json.RawMessage{
		banktypes.ModuleName: json.RawMessage(`{"balances":`),
	})
	if err == nil || !strings.Contains(err.Error(), "decode bank module genesis") {
		t.Fatalf("expected bank genesis decode error, got %v", err)
	}
}

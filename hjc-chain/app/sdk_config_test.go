package app

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestConfigureSDKAddressPrefixes(t *testing.T) {
	config := sdk.NewConfig()
	setSDKAddressPrefixes(config)
	config.Seal()

	if got := config.GetBech32AccountAddrPrefix(); got != "cosmos" {
		t.Fatalf("account prefix = %q, want cosmos", got)
	}
	if got := config.GetBech32ValidatorAddrPrefix(); got != "cosmosvaloper" {
		t.Fatalf("validator prefix = %q, want cosmosvaloper", got)
	}
	if got := config.GetBech32ConsensusAddrPrefix(); got != "cosmosvalcons" {
		t.Fatalf("consensus prefix = %q, want cosmosvalcons", got)
	}
}

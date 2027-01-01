package app

import "testing"

func TestApprovedChainParameters(t *testing.T) {
	if ChainName != "HJC" {
		t.Fatalf("ChainName = %q, want HJC", ChainName)
	}
	if ChainID != "hjc-local-1" {
		t.Fatalf("ChainID = %q, want hjc-local-1", ChainID)
	}
	if AddressPrefix != "cosmos" {
		t.Fatalf("AddressPrefix = %q, want cosmos", AddressPrefix)
	}
	if BaseDenom != "uhjc" || DisplayDenom != "HJC" {
		t.Fatalf("unexpected denomination configuration: base=%q display=%q", BaseDenom, DisplayDenom)
	}
	if DisplayDenomExponent != 6 {
		t.Fatalf("DisplayDenomExponent = %d, want 6", DisplayDenomExponent)
	}
	if MaxSupplyBaseUnits != 21_000_000_000_000 {
		t.Fatalf("MaxSupplyBaseUnits = %d, want 21000000000000", MaxSupplyBaseUnits)
	}
}

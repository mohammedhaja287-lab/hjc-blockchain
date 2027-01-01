package app

import "testing"

func TestHJCDenomMetadata(t *testing.T) {
	metadata := HJCDenomMetadata()
	if err := metadata.Validate(); err != nil {
		t.Fatalf("HJC denomination metadata is invalid: %v", err)
	}
	if metadata.Base != "uhjc" {
		t.Fatalf("base denom = %q, want uhjc", metadata.Base)
	}
	if metadata.Display != "HJC" {
		t.Fatalf("display denom = %q, want HJC", metadata.Display)
	}
	if len(metadata.DenomUnits) != 2 {
		t.Fatalf("got %d denomination units, want 2", len(metadata.DenomUnits))
	}
	if metadata.DenomUnits[1].Exponent != 6 {
		t.Fatalf("HJC display exponent = %d, want 6", metadata.DenomUnits[1].Exponent)
	}
}

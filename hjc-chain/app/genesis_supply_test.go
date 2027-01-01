package app

import (
	"strings"
	"testing"
)

func TestValidateGenesisSupply(t *testing.T) {
	tests := []struct {
		name    string
		supply  int64
		wantErr string
	}{
		{name: "zero supply", supply: 0},
		{name: "at maximum", supply: MaxSupplyBaseUnits},
		{name: "below maximum", supply: MaxSupplyBaseUnits - 1},
		{name: "negative supply", supply: -1, wantErr: "cannot be negative"},
		{name: "above maximum", supply: MaxSupplyBaseUnits + 1, wantErr: "exceeds maximum"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateGenesisSupply(tt.supply)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

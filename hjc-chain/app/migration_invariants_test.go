package app

import (
	"context"
	"strings"
	"testing"

	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

func TestValidateHJCSupplyInvariant(t *testing.T) {
	tests := []struct {
		name    string
		supply  sdkmath.Int
		wantErr string
	}{
		{name: "zero", supply: sdkmath.ZeroInt()},
		{name: "below cap", supply: sdkmath.NewInt(MaxSupplyBaseUnits - 1)},
		{name: "exact cap", supply: sdkmath.NewInt(MaxSupplyBaseUnits)},
		{name: "above cap", supply: sdkmath.NewInt(MaxSupplyBaseUnits + 1), wantErr: "exceeds maximum"},
		{name: "negative", supply: sdkmath.NewInt(-1), wantErr: "negative"},
		{name: "unavailable", supply: sdkmath.Int{}, wantErr: "unavailable"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateHJCSupplyInvariant(tc.supply)
			if tc.wantErr == "" && err != nil {
				t.Fatalf("unexpected invariant error: %v", err)
			}
			if tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestNewHJCGuardedModuleMigrationHandlerRequiresInvariants(t *testing.T) {
	handler := NewHJCGuardedModuleMigrationHandler(&module.Manager{}, nil)
	_, err := handler(context.Background(), upgradetypes.Plan{}, module.VersionMap{"auth": 1})
	if err == nil || !strings.Contains(err.Error(), "post-migration invariant") {
		t.Fatalf("expected missing invariant error, got %v", err)
	}
}

func TestNewHJCGuardedModuleMigrationHandlerRejectsNilInvariant(t *testing.T) {
	handler := NewHJCGuardedModuleMigrationHandler(&module.Manager{}, nil, nil)
	_, err := handler(context.Background(), upgradetypes.Plan{}, module.VersionMap{"auth": 1})
	if err == nil || !strings.Contains(err.Error(), "post-migration invariant") {
		t.Fatalf("expected nil invariant error, got %v", err)
	}
}

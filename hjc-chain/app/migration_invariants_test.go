package app

import (
	"context"
	"strings"
	"testing"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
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

type testHJCBankSupplyReader struct {
	coin       sdk.Coin
	lastDenom  string
	readCount  int
}

func (r *testHJCBankSupplyReader) GetSupply(_ context.Context, denom string) sdk.Coin {
	r.lastDenom = denom
	r.readCount++
	return r.coin
}

func TestNewHJCBankSupplyInvariantReadsLiveBaseDenom(t *testing.T) {
	reader := &testHJCBankSupplyReader{
		coin: sdk.NewCoin(BaseDenom, sdkmath.NewInt(MaxSupplyBaseUnits)),
	}
	invariant := NewHJCBankSupplyInvariant(reader)
	if err := invariant(context.Background(), module.VersionMap{}); err != nil {
		t.Fatalf("exact-cap live bank supply should pass: %v", err)
	}
	if reader.lastDenom != BaseDenom {
		t.Fatalf("bank keeper queried denom %q; expected %q", reader.lastDenom, BaseDenom)
	}
	if reader.readCount != 1 {
		t.Fatalf("expected exactly one live bank supply read, got %d", reader.readCount)
	}
}

func TestNewHJCBankSupplyInvariantRejectsOverCapLiveSupply(t *testing.T) {
	reader := &testHJCBankSupplyReader{
		coin: sdk.NewCoin(BaseDenom, sdkmath.NewInt(MaxSupplyBaseUnits+1)),
	}
	err := NewHJCBankSupplyInvariant(reader)(context.Background(), module.VersionMap{})
	if err == nil || !strings.Contains(err.Error(), "exceeds maximum") {
		t.Fatalf("expected live over-cap supply to fail, got %v", err)
	}
}

func TestNewHJCBankSupplyInvariantRejectsUnexpectedDenom(t *testing.T) {
	reader := &testHJCBankSupplyReader{
		coin: sdk.NewCoin("other", sdkmath.NewInt(1)),
	}
	err := NewHJCBankSupplyInvariant(reader)(context.Background(), module.VersionMap{})
	if err == nil || !strings.Contains(err.Error(), "expected") {
		t.Fatalf("expected unexpected bank supply denom to fail, got %v", err)
	}
}

func TestNewHJCBankSupplyInvariantRejectsMissingKeeper(t *testing.T) {
	err := NewHJCBankSupplyInvariant(nil)(context.Background(), module.VersionMap{})
	if err == nil || !strings.Contains(err.Error(), "bank keeper is required") {
		t.Fatalf("expected missing bank keeper error, got %v", err)
	}
}

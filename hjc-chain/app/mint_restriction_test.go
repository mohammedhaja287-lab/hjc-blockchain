package app

import (
	"context"
	"strings"
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

func TestHJCMintingRestriction(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name           string
		current        int64
		mint           int64
		denom          string
		wantErr        bool
		wantErrContain string
	}{
		{name: "below cap", current: 100, mint: 50, denom: BaseDenom},
		{name: "exactly cap", current: MaxSupplyBaseUnits - 1, mint: 1, denom: BaseDenom},
		{name: "above cap", current: MaxSupplyBaseUnits, mint: 1, denom: BaseDenom, wantErr: true, wantErrContain: "maximum supply"},
		{name: "other denomination", current: MaxSupplyBaseUnits, mint: 100, denom: "uatom", wantErr: true, wantErrContain: "native denomination"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restriction := HJCMintingRestriction(func(context.Context, string) sdk.Coin {
				return sdk.NewInt64Coin(BaseDenom, tt.current)
			})
			err := restriction(ctx, sdk.NewCoins(sdk.NewInt64Coin(tt.denom, tt.mint)))
			if (err != nil) != tt.wantErr {
				t.Fatalf("restriction error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), tt.wantErrContain) {
				t.Fatalf("error = %v, want substring %q", err, tt.wantErrContain)
			}
		})
	}
}

func TestHJCMintingRestrictionRejectsInvalidConfiguration(t *testing.T) {
	ctx := context.Background()
	if err := HJCMintingRestriction(nil)(ctx, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1))); err == nil {
		t.Fatal("expected missing supply reader to be rejected")
	}
}

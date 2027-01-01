package app

import (
	"testing"

	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

func TestValidateBankGenesisSupply(t *testing.T) {
	tests := []struct {
		name    string
		balance sdk.Coin
		wantErr bool
	}{
		{name: "within cap", balance: sdk.NewInt64Coin(BaseDenom, 100)},
		{name: "exact cap", balance: sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits)},
		{name: "above cap", balance: sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits+1), wantErr: true},
		{name: "other denomination", balance: sdk.NewInt64Coin("uatom", MaxSupplyBaseUnits+1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			balances := []banktypes.Balance{{Address: "genesis-account", Coins: sdk.NewCoins(tt.balance)}}
			err := ValidateBankGenesisSupply(balances)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateBankGenesisSupply() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

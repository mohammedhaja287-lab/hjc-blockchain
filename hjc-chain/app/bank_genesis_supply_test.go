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
			genesis := banktypes.DefaultGenesisState()
			genesis.Balances = []banktypes.Balance{{
				Address: sdk.AccAddress(make([]byte, 20)).String(),
				Coins:   sdk.NewCoins(tt.balance),
			}}
			genesis.Supply = sdk.NewCoins(tt.balance)
			err := ValidateBankGenesisSupply(*genesis)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateBankGenesisSupply() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateBankGenesisSupplyRejectsInconsistentSupply(t *testing.T) {
	genesis := banktypes.DefaultGenesisState()
	genesis.Balances = []banktypes.Balance{{
		Address: sdk.AccAddress(make([]byte, 20)).String(),
		Coins:   sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 100)),
	}}
	genesis.Supply = sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 101))
	if err := ValidateBankGenesisSupply(*genesis); err == nil {
		t.Fatal("expected inconsistent bank genesis supply to be rejected")
	}
}

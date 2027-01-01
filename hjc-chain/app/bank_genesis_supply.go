package app

import (
	"fmt"

	sdkmath "cosmossdk.io/math"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// ValidateBankGenesisSupply checks the aggregate uhjc balances in bank genesis.
// Call it after banktypes.GenesisState.Validate and before module genesis runs.
func ValidateBankGenesisSupply(balances []banktypes.Balance) error {
	total := sdkmath.ZeroInt()
	for _, balance := range balances {
		total = total.Add(balance.Coins.AmountOf(BaseDenom))
	}
	maxSupply := sdkmath.NewInt(MaxSupplyBaseUnits)
	if total.GT(maxSupply) {
		return fmt.Errorf("genesis HJC supply %s uhjc exceeds maximum %s uhjc", total, maxSupply)
	}
	return nil
}

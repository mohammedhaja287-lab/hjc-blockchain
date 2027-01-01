package app

import (
	"fmt"

	sdkmath "cosmossdk.io/math"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// ValidateBankGenesisSupply validates the bank genesis state and rejects an
// aggregate uhjc balance above the HJC maximum. Call this before bank module
// InitGenesis so invalid supply never enters consensus state.
func ValidateBankGenesisSupply(genesis banktypes.GenesisState) error {
	if err := genesis.Validate(); err != nil {
		return fmt.Errorf("invalid bank genesis: %w", err)
	}

	total := sdkmath.ZeroInt()
	for _, balance := range genesis.Balances {
		total = total.Add(balance.Coins.AmountOf(BaseDenom))
	}
	maxSupply := sdkmath.NewInt(MaxSupplyBaseUnits)
	if total.GT(maxSupply) {
		return fmt.Errorf("genesis HJC supply %s uhjc exceeds maximum %s uhjc", total, maxSupply)
	}
	return nil
}

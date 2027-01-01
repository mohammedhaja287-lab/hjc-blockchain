package app

import "fmt"

// ValidateGenesisSupply checks the aggregate initial HJC supply against the
// chain's configured cap. The application must call this during genesis
// validation; this helper alone does not enforce the cap during transactions
// or minting.
func ValidateGenesisSupply(totalBaseUnits int64) error {
	if totalBaseUnits < 0 {
		return fmt.Errorf("genesis supply cannot be negative: %d", totalBaseUnits)
	}
	if totalBaseUnits > MaxSupplyBaseUnits {
		return fmt.Errorf("genesis supply %d uhjc exceeds maximum %d uhjc", totalBaseUnits, MaxSupplyBaseUnits)
	}
	return nil
}

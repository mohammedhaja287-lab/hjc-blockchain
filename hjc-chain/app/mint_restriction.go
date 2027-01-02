package app

import (
	"context"
	"fmt"

	sdkmath "cosmossdk.io/math"
	sdk "github.com/cosmos/cosmos-sdk/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

// HJCMintingRestriction returns a bank-module mint restriction that prevents
// the aggregate uhjc supply from exceeding the HJC maximum. The application
// must install this restriction on its BankKeeper; defining it alone does not
// activate consensus enforcement.
func HJCMintingRestriction(
	currentSupply func(context.Context, string) sdk.Coin,
) banktypes.MintingRestrictionFn {
	return func(ctx context.Context, coins sdk.Coins) error {
		if !coins.IsValid() {
			return fmt.Errorf("invalid mint amount: %s", coins)
		}
		if currentSupply == nil {
			return fmt.Errorf("HJC mint restriction has no supply reader")
		}

		for _, coin := range coins {
			if coin.Denom != BaseDenom {
				return fmt.Errorf("HJC minting is restricted to the native denomination %q; got %q", BaseDenom, coin.Denom)
			}
			supply := currentSupply(ctx, BaseDenom).Amount
			nextSupply := supply.Add(coin.Amount)
			maxSupply := sdkmath.NewInt(MaxSupplyBaseUnits)
			if nextSupply.GT(maxSupply) {
				return fmt.Errorf(
					"mint would exceed HJC maximum supply: current %s uhjc, mint %s uhjc, maximum %s uhjc",
					supply, coin.Amount, maxSupply,
				)
			}
		}
		return nil
	}
}

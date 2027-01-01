package app

import bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"

// EnforceHJCSupplyCap attaches the HJC maximum-supply restriction to a bank
// keeper. The application constructor must use the returned keeper everywhere
// (including when constructing mint, staking, and distribution keepers).
//
// This protects the bank keeper's MintCoins path. The application must also
// call ValidateBankGenesisSupply during genesis validation and audit any custom
// module that can mutate supply outside the bank keeper's restricted mint path.
func EnforceHJCSupplyCap(bankKeeper bankkeeper.BaseKeeper) bankkeeper.BaseKeeper {
	return bankKeeper.WithMintCoinsRestriction(
		HJCMintingRestriction(bankKeeper.GetSupply),
	)
}

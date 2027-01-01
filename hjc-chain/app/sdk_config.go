package app

import sdk "github.com/cosmos/cosmos-sdk/types"

// ConfigureSDKAddressPrefixes applies HJC's approved Cosmos Bech32 prefixes
// and seals the SDK config. Call this exactly once, before constructing
// codecs, keepers, or the BaseApp.
func ConfigureSDKAddressPrefixes() {
	config := sdk.GetConfig()
	config.SetBech32PrefixForAccount(AddressPrefix, AddressPrefix+"pub")
	config.SetBech32PrefixForValidator(
		AddressPrefix+"valoper",
		AddressPrefix+"valoperpub",
	)
	config.SetBech32PrefixForConsensusNode(
		AddressPrefix+"valcons",
		AddressPrefix+"valconspub",
	)
	config.Seal()
}

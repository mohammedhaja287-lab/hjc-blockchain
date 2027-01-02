package app

import (
	"sync"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

var configureSDKAddressPrefixesOnce sync.Once

// setSDKAddressPrefixes applies HJC's approved Cosmos Bech32 prefixes to an
// unsealed SDK config. Keeping this separate makes the configuration testable
// without mutating the process-wide SDK config.
func setSDKAddressPrefixes(config *sdk.Config) {
	config.SetBech32PrefixForAccount(AddressPrefix, AddressPrefix+"pub")
	config.SetBech32PrefixForValidator(
		AddressPrefix+"valoper",
		AddressPrefix+"valoperpub",
	)
	config.SetBech32PrefixForConsensusNode(
		AddressPrefix+"valcons",
		AddressPrefix+"valconspub",
	)
}

// ConfigureSDKAddressPrefixes applies HJC's approved Cosmos Bech32 prefixes
// and seals the SDK config. Call this exactly once, before constructing
// codecs, keepers, or the BaseApp.
func ConfigureSDKAddressPrefixes() {
	configureSDKAddressPrefixesOnce.Do(func() {
		config := sdk.GetConfig()
		setSDKAddressPrefixes(config)
		config.Seal()
	})
}

// Package app contains HJC application-level chain parameters.
package app

const (
	// ChainName is the human-readable name of the HJC blockchain.
	ChainName = "HJC"

	// ChainID is the development chain identifier. Production chain IDs
	// must be chosen and frozen before a public network launch.
	ChainID = "hjc-local-1"

	// AddressPrefix is intentionally kept as "cosmos", as approved.
	AddressPrefix = "cosmos"

	// BaseDenom is the smallest HJC unit: 1 HJC = 1,000,000 uhjc.
	BaseDenom = "uhjc"

	// DisplayDenom is the user-facing HJC denomination.
	DisplayDenom = "HJC"

	// DisplayDenomExponent defines the decimal places shown for HJC.
	DisplayDenomExponent uint32 = 6

	// MaxSupplyBaseUnits is 21,000,000 HJC expressed in uhjc.
	// Genesis validation and the restricted bank keeper enforce this cap
	// across initial allocation and all bank-keeper mint operations.
	MaxSupplyBaseUnits int64 = 21_000_000_000_000
)

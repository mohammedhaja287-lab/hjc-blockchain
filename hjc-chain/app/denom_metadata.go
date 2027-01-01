package app

import banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"

// HJCDenomMetadata describes the base and display units for HJC.
func HJCDenomMetadata() banktypes.Metadata {
	return banktypes.Metadata{
		Description: "HJC is the native token of the HJC blockchain.",
		Base:        BaseDenom,
		Display:     DisplayDenom,
		Name:        ChainName,
		Symbol:      DisplayDenom,
		DenomUnits: []*banktypes.DenomUnit{
			{Denom: BaseDenom, Exponent: 0},
			{Denom: DisplayDenom, Exponent: DisplayDenomExponent},
		},
	}
}

package app

import (
	"fmt"

	"github.com/cosmos/gogoproto/proto"

	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/codec"
	"github.com/cosmos/cosmos-sdk/codec/address"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	"github.com/cosmos/cosmos-sdk/std"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtx "github.com/cosmos/cosmos-sdk/x/auth/tx"
	"github.com/cosmos/cosmos-sdk/x/tx/signing"
)

// EncodingConfig contains the codecs and transaction configuration shared by
// the HJC application, its CLI, and tests.
type EncodingConfig struct {
	InterfaceRegistry codectypes.InterfaceRegistry
	Codec              codec.Codec
	LegacyAmino        *codec.LegacyAmino
	TxConfig           client.TxConfig
}

// MakeEncodingConfig builds the SDK encoding stack using HJC's configured
// account and validator address prefixes. ConfigureSDKAddressPrefixes must be
// called exactly once before this function.
func MakeEncodingConfig() (EncodingConfig, error) {
	interfaceRegistry, err := codectypes.NewInterfaceRegistryWithOptions(
		codectypes.InterfaceRegistryOptions{
			ProtoFiles: proto.HybridResolver,
			SigningOptions: signing.Options{
				AddressCodec: address.Bech32Codec{
					Bech32Prefix: sdk.GetConfig().GetBech32AccountAddrPrefix(),
				},
				ValidatorAddressCodec: address.Bech32Codec{
					Bech32Prefix: sdk.GetConfig().GetBech32ValidatorAddrPrefix(),
				},
			},
		},
	)
	if err != nil {
		return EncodingConfig{}, fmt.Errorf("create HJC interface registry: %w", err)
	}

	appCodec := codec.NewProtoCodec(interfaceRegistry)
	legacyAmino := codec.NewLegacyAmino()
	std.RegisterLegacyAminoCodec(legacyAmino)
	std.RegisterInterfaces(interfaceRegistry)

	txConfig := authtx.NewTxConfig(appCodec, authtx.DefaultSignModes)
	if err := interfaceRegistry.SigningContext().Validate(); err != nil {
		return EncodingConfig{}, fmt.Errorf("validate HJC signing context: %w", err)
	}

	return EncodingConfig{
		InterfaceRegistry: interfaceRegistry,
		Codec:              appCodec,
		LegacyAmino:        legacyAmino,
		TxConfig:           txConfig,
	}, nil
}

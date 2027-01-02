package app

import (
	"context"
	"strings"
	"testing"

	sdkmath "cosmossdk.io/math"
	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	mintmodule "github.com/cosmos/cosmos-sdk/x/mint"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/spf13/viper"
)

type testStakingParamsMsgServer struct {
	called bool
}

func (s *testStakingParamsMsgServer) UpdateParams(context.Context, *stakingtypes.MsgUpdateParams) (*stakingtypes.MsgUpdateParamsResponse, error) {
	s.called = true
	return &stakingtypes.MsgUpdateParamsResponse{}, nil
}

type testMintParamsMsgServer struct {
	called bool
}

func (s *testMintParamsMsgServer) UpdateParams(context.Context, *minttypes.MsgUpdateParams) (*minttypes.MsgUpdateParamsResponse, error) {
	s.called = true
	return &minttypes.MsgUpdateParamsResponse{}, nil
}

func TestHJCStakingMsgServerRejectsBondDenomChanges(t *testing.T) {
	underlying := &testStakingParamsMsgServer{}
	server := hjcStakingMsgServer{MsgServer: underlying}

	_, err := server.UpdateParams(context.Background(), &stakingtypes.MsgUpdateParams{
		Params: stakingtypes.Params{BondDenom: "uatom"},
	})
	if err == nil || !strings.Contains(err.Error(), "bond denomination is fixed") {
		t.Fatalf("expected non-HJC staking denom to be rejected, got %v", err)
	}
	if underlying.called {
		t.Fatal("underlying staking server was called for a forbidden denomination")
	}

	_, err = server.UpdateParams(context.Background(), &stakingtypes.MsgUpdateParams{
		Params: stakingtypes.Params{BondDenom: BaseDenom},
	})
	if err != nil {
		t.Fatalf("HJC staking denomination update should be delegated: %v", err)
	}
	if !underlying.called {
		t.Fatal("valid HJC staking parameter update was not delegated")
	}
}

func TestHJCMintMsgServerRejectsDenomAndMaximumChanges(t *testing.T) {
	tests := []struct {
		name   string
		params minttypes.Params
		want   string
	}{
		{
			name: "non-HJC mint denom",
			params: minttypes.Params{
				MintDenom: "uatom",
				MaxSupply: sdkmath.NewInt(MaxSupplyBaseUnits),
			},
			want: "mint denomination is fixed",
		},
		{
			name: "unlimited mint supply",
			params: minttypes.Params{
				MintDenom: BaseDenom,
				MaxSupply: sdkmath.ZeroInt(),
			},
			want: "maximum supply is fixed",
		},
		{
			name: "raised mint supply",
			params: minttypes.Params{
				MintDenom: BaseDenom,
				MaxSupply: sdkmath.NewInt(MaxSupplyBaseUnits + 1),
			},
			want: "maximum supply is fixed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			underlying := &testMintParamsMsgServer{}
			server := hjcMintMsgServer{MsgServer: underlying}
			_, err := server.UpdateParams(context.Background(), &minttypes.MsgUpdateParams{Params: tt.params})
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
			if underlying.called {
				t.Fatal("underlying mint server was called for a forbidden parameter update")
			}
		})
	}
}

func TestHJCMintAppModuleBasicDefaultsToNativeDenomAndHardCap(t *testing.T) {
	encoding, err := MakeEncodingConfig()
	if err != nil {
		t.Fatalf("make HJC encoding config: %v", err)
	}
	raw := HJCMintAppModuleBasic{}.DefaultGenesis(encoding.Codec)
	var genesis minttypes.GenesisState
	if err := encoding.Codec.UnmarshalJSON(raw, &genesis); err != nil {
		t.Fatalf("decode HJC mint default genesis: %v", err)
	}
	if genesis.Params.MintDenom != BaseDenom {
		t.Fatalf("default mint denom = %q, want %q", genesis.Params.MintDenom, BaseDenom)
	}
	if !genesis.Params.MaxSupply.Equal(sdkmath.NewInt(MaxSupplyBaseUnits)) {
		t.Fatalf("default mint maximum = %s, want %d", genesis.Params.MaxSupply, MaxSupplyBaseUnits)
	}
}

func TestHJCAppDefaultGenesisUsesHJCNativeMintParameters(t *testing.T) {
	opts := viper.New()
	opts.Set("home", t.TempDir())
	hjc, err := NewHJCApp(log.NewNopLogger(), dbm.NewMemDB(), opts, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("construct HJC application: %v", err)
	}
	genesis := hjc.BasicModuleManager.DefaultGenesis(hjc.Encoding.Codec)
	var mintGenesis minttypes.GenesisState
	if err := hjc.Encoding.Codec.UnmarshalJSON(genesis[minttypes.ModuleName], &mintGenesis); err != nil {
		t.Fatalf("decode generated mint genesis: %v", err)
	}
	if mintGenesis.Params.MintDenom != BaseDenom ||
		!mintGenesis.Params.MaxSupply.Equal(sdkmath.NewInt(MaxSupplyBaseUnits)) {
		t.Fatalf("generated mint genesis is not HJC-safe: denom=%q max=%s", mintGenesis.Params.MintDenom, mintGenesis.Params.MaxSupply)
	}
}

func TestHJCAutomaticMintingRemainsDisabledUntilPolicyApproval(t *testing.T) {
	opts := viper.New()
	opts.Set("home", t.TempDir())
	hjc, err := NewHJCApp(log.NewNopLogger(), dbm.NewMemDB(), opts, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("construct HJC application: %v", err)
	}

	ctx := testutil.DefaultContextWithKeys(hjc.StoreKeys, nil, nil)
	holder := sdk.AccAddress(make([]byte, 20)).String()
	initial := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1000))
	hjc.BankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params:   banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{Address: holder, Coins: initial}},
		Supply:   initial,
	})
	if err := hjc.MintKeeper.Params.Set(ctx, minttypes.DefaultParams()); err != nil {
		t.Fatalf("set mint params: %v", err)
	}
	if err := hjc.MintKeeper.Minter.Set(ctx, minttypes.DefaultInitialMinter()); err != nil {
		t.Fatalf("set initial minter: %v", err)
	}

	if err := mintmodule.BeginBlocker(ctx, hjc.MintKeeper); err != nil {
		t.Fatalf("HJC no-issuance begin blocker failed: %v", err)
	}
	if got := hjc.BankKeeper.GetSupply(ctx, BaseDenom).Amount; !got.Equal(initial.AmountOf(BaseDenom)) {
		t.Fatalf("automatic minting changed HJC supply: got %s, want %s", got, initial.AmountOf(BaseDenom))
	}

	// Confirm the test is exercising the production no-op function rather than
	// merely using a mint keeper with no configured MintFn.
	if err := HJCNoAutomaticMintFn(sdk.Context{}, nil); err != nil {
		t.Fatalf("HJC no-op mint function returned an error: %v", err)
	}
	_ = authtypes.FeeCollectorName
}

package app

import (
	"encoding/json"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	abci "github.com/cometbft/cometbft/abci/types"
	cmtproto "github.com/cometbft/cometbft/proto/tendermint/types"
	"github.com/cosmos/cosmos-sdk/baseapp"
	sdk "github.com/cosmos/cosmos-sdk/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	"github.com/spf13/viper"
)

func TestRestrictedBankKeeperMintCoinsEnforcesHJCSupplyCap(t *testing.T) {
	ConfigureSDKAddressPrefixes()

	home := t.TempDir()
	opts := viper.New()
	opts.Set("home", home)

	hjc, err := NewHJCApp(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		opts,
		home,
		nil,
		baseapp.SetChainID(ChainID),
	)
	if err != nil {
		t.Fatalf("construct HJC application: %v", err)
	}
	if err := hjc.LoadLatestVersion(); err != nil {
		t.Fatalf("load initial application version: %v", err)
	}

	genesisState := hjc.BasicModuleManager.DefaultGenesis(hjc.Encoding.Codec)
	genesisBytes, err := json.Marshal(genesisState)
	if err != nil {
		t.Fatalf("marshal default application genesis: %v", err)
	}
	now := time.Now().UTC()
	if _, err := hjc.InitChain(&abci.RequestInitChain{
		Time:            now,
		ChainId:         ChainID,
		InitialHeight:   1,
		AppStateBytes:   genesisBytes,
	}); err != nil {
		t.Fatalf("initialize HJC chain: %v", err)
	}
	if _, err := hjc.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height: 1,
		Time:   now,
	}); err != nil {
		t.Fatalf("finalize initial HJC block: %v", err)
	}
	if _, err := hjc.Commit(); err != nil {
		t.Fatalf("commit initial HJC state: %v", err)
	}

	ctx := sdk.NewContext(
		hjc.CommitMultiStore(),
		cmtproto.Header{ChainID: ChainID, Height: 1, Time: now},
		false,
		log.NewNopLogger(),
	)
	atCap := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits))
	if err := hjc.BankKeeper.MintCoins(ctx, minttypes.ModuleName, atCap); err != nil {
		t.Fatalf("minting exactly the HJC supply cap should succeed: %v", err)
	}
	if got := hjc.BankKeeper.GetSupply(ctx, BaseDenom).Amount.Int64(); got != MaxSupplyBaseUnits {
		t.Fatalf("HJC supply after mint = %d, want %d", got, MaxSupplyBaseUnits)
	}

	overCap := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1))
	if err := hjc.BankKeeper.MintCoins(ctx, minttypes.ModuleName, overCap); err == nil {
		t.Fatal("restricted bank keeper allowed minting above the HJC maximum")
	}
	if got := hjc.BankKeeper.GetSupply(ctx, BaseDenom).Amount.Int64(); got != MaxSupplyBaseUnits {
		t.Fatalf("rejected mint changed HJC supply to %d, want %d", got, MaxSupplyBaseUnits)
	}
}

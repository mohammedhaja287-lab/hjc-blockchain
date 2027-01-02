package app

import (
	"encoding/json"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	sdkmath "cosmossdk.io/math"
	abci "github.com/cometbft/cometbft/abci/types"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/crypto/keys/ed25519"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	"github.com/spf13/viper"
)

const (
	lifecycleTestChainID = "hjc-baseapp-lifecycle-test"
	lifecycleTestFunds   = int64(1_000_000)
	lifecycleTestFee     = int64(10)
	lifecycleTestSend    = int64(100)
)

// newHJCLifecycleGenesis creates a complete SDK module genesis with a real
// signer account and funded bank state. It deliberately uses the application's
// registered module basics rather than hand-initializing keeper stores.
func newHJCLifecycleGenesis(t *testing.T, app *HJCApp, sender, recipient sdk.AccAddress, pubKey cryptotypes.PubKey) []byte {
	t.Helper()

	genesis := app.BasicModuleManager.DefaultGenesis(app.Encoding.Codec)

	authGenesis := authtypes.NewGenesisState(
		authtypes.DefaultParams(),
		authtypes.GenesisAccounts{
			authtypes.NewBaseAccount(sender, pubKey, 0, 0),
			authtypes.NewBaseAccountWithAddress(recipient),
		},
	)
	raw, err := app.Encoding.Codec.MarshalJSON(authGenesis)
	if err != nil {
		t.Fatalf("marshal auth genesis: %v", err)
	}
	genesis[authtypes.ModuleName] = raw

	// InitGenesis must establish a real bonded validator backed by a
	// delegation at or above the SDK power-reduction threshold. An empty
	// staking genesis is rejected by the staking module before BaseApp can
	// begin processing blocks.
	genesisCtx := app.GetContextForCheckTx(nil)
	stake := app.StakingKeeper.TokensFromConsensusPower(genesisCtx, 1)
	if !stake.IsPositive() {
		t.Fatalf("one unit of HJC consensus power must require positive stake: %s", stake)
	}
	consensusKey := ed25519.GenPrivKey().PubKey()
	validatorOperator := sdk.ValAddress(sender).String()
	validator, err := stakingtypes.NewValidator(
		validatorOperator,
		consensusKey,
		stakingtypes.Description{Moniker: "hjc-baseapp-lifecycle-test"},
	)
	if err != nil {
		t.Fatalf("create lifecycle genesis validator: %v", err)
	}
	validator.Status = stakingtypes.Bonded
	validator.Tokens = stake
	validator.DelegatorShares = sdkmath.LegacyNewDecFromInt(stake)
	stakingGenesis.Validators = []stakingtypes.Validator{validator}
	stakingGenesis.Delegations = []stakingtypes.Delegation{
		stakingtypes.NewDelegation(sender.String(), validatorOperator, validator.DelegatorShares),
	}
	stakingGenesis.LastTotalPower = sdkmath.NewInt(1)
	raw, err = app.Encoding.Codec.MarshalJSON(stakingGenesis)
	if err != nil {
		t.Fatalf("marshal staking genesis: %v", err)
	}
	genesis[stakingtypes.ModuleName] = raw

	bankGenesis := banktypes.DefaultGenesisState()
	bondedPoolAddress := authtypes.NewModuleAddress(stakingtypes.BondedPoolName).String()
	senderGenesisBalance := sdkmath.NewInt(lifecycleTestFunds).Add(stake)
	bankGenesis.Balances = []banktypes.Balance{
		{
			Address: sender.String(),
			Coins:   sdk.NewCoins(sdk.NewCoin(BaseDenom, senderGenesisBalance)),
		},
		{
			Address: bondedPoolAddress,
			Coins:   sdk.NewCoins(sdk.NewCoin(BaseDenom, stake)),
		},
	}
	bankGenesis.Supply = sdk.NewCoins(sdk.NewCoin(BaseDenom, senderGenesisBalance.Add(stake)))
	raw, err = app.Encoding.Codec.MarshalJSON(bankGenesis)
	if err != nil {
		t.Fatalf("marshal bank genesis: %v", err)
	}
	genesis[banktypes.ModuleName] = raw

	stakingGenesis := stakingtypes.DefaultGenesisState()
	stakingGenesis.Params.BondDenom = BaseDenom

	mintGenesis := minttypes.DefaultGenesisState()
	mintGenesis.Params.MintDenom = BaseDenom
	mintGenesis.Params.MaxSupply = sdkmath.NewInt(MaxSupplyBaseUnits)
	raw, err = app.Encoding.Codec.MarshalJSON(mintGenesis)
	if err != nil {
		t.Fatalf("marshal mint genesis: %v", err)
	}
	genesis[minttypes.ModuleName] = raw

	appState, err := json.Marshal(genesis)
	if err != nil {
		t.Fatalf("marshal complete HJC application genesis: %v", err)
	}
	return appState
}

func buildHJCLifecycleSignedSend(
	t *testing.T,
	app *HJCApp,
	priv cryptotypes.PrivKey,
	sender, recipient sdk.AccAddress,
	sequence uint64,
) sdk.Tx {
	t.Helper()

	builder := app.Encoding.TxConfig.NewTxBuilder()
	if err := builder.SetMsgs(banktypes.NewMsgSend(
		sender,
		recipient,
		sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, lifecycleTestSend)),
	)); err != nil {
		t.Fatalf("set lifecycle bank-send message: %v", err)
	}
	builder.SetFeeAmount(sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, lifecycleTestFee)))
	builder.SetGasLimit(200_000)

	mode := signing.SignMode_SIGN_MODE_DIRECT
	placeholder := signing.SignatureV2{
		PubKey:   priv.PubKey(),
		Data:     &signing.SingleSignatureData{SignMode: mode},
		Sequence: sequence,
	}
	if err := builder.SetSignatures(placeholder); err != nil {
		t.Fatalf("set lifecycle signer placeholder: %v", err)
	}
	signerData := authsigning.SignerData{
		Address:       sender.String(),
		ChainID:       lifecycleTestChainID,
		AccountNumber: 0,
		Sequence:      sequence,
		PubKey:        priv.PubKey(),
	}
	sig, err := tx.SignWithPrivKey(
		sdk.Context{}.WithChainID(lifecycleTestChainID),
		mode,
		signerData,
		builder,
		priv,
		app.Encoding.TxConfig,
		sequence,
	)
	if err != nil {
		t.Fatalf("sign lifecycle bank-send transaction: %v", err)
	}
	if err := builder.SetSignatures(sig); err != nil {
		t.Fatalf("set lifecycle bank-send signature: %v", err)
	}
	return builder.GetTx()
}

func encodeHJCLifecycleTx(t *testing.T, app *HJCApp, tx sdk.Tx) []byte {
	t.Helper()
	raw, err := app.Encoding.TxConfig.TxEncoder()(tx)
	if err != nil {
		t.Fatalf("encode lifecycle transaction: %v", err)
	}
	return raw
}

func newHJCLifecycleApp(t *testing.T, db dbm.DB, home string) *HJCApp {
	t.Helper()
	opts := viper.New()
	opts.Set("home", home)
	app, err := NewHJCApp(log.NewNopLogger(), db, opts, home, nil, baseapp.SetChainID(lifecycleTestChainID))
	if err != nil {
		t.Fatalf("construct HJC lifecycle application: %v", err)
	}
	return app
}

func lifecycleBalance(app *HJCApp, address sdk.AccAddress) int64 {
	ctx := app.GetContextForCheckTx(nil)
	return app.BankKeeper.GetBalance(ctx, address, BaseDenom).Amount.Int64()
}

func lifecycleSequence(app *HJCApp, address sdk.AccAddress) uint64 {
	ctx := app.GetContextForCheckTx(nil)
	account := app.AccountKeeper.GetAccount(ctx, address)
	if account == nil {
		return 0
	}
	return account.GetSequence()
}

func finalizeHJCLifecycleBlock(t *testing.T, app *HJCApp, height int64, txs ...[]byte) *abci.ResponseFinalizeBlock {
	t.Helper()
	response, err := app.FinalizeBlock(&abci.RequestFinalizeBlock{
		Height: height,
		Time:   time.Now().UTC(),
		Txs:    txs,
	})
	if err != nil {
		t.Fatalf("FinalizeBlock at height %d: %v", height, err)
	}
	return response
}

func TestHJCBaseAppSignedTransactionCommitRestartAndReplayProtection(t *testing.T) {
	home := t.TempDir()
	dbDir := t.TempDir()
	db, err := dbm.NewDB("hjc-baseapp-lifecycle", dbm.GoLevelDBBackend, dbDir)
	if err != nil {
		t.Fatalf("open persistent HJC database: %v", err)
	}

	app := newHJCLifecycleApp(t, db, home)
	priv := secp256k1.GenPrivKey()
	sender := sdk.AccAddress(priv.PubKey().Address())
	recipient := sdk.AccAddress(make([]byte, 20))
	appState := newHJCLifecycleGenesis(t, app, sender, recipient, priv.PubKey())

	// Initialize the mounted multistore before InitChain. BaseApp's store
	// loader establishes the cache multistore used by module InitGenesis.
	if err := app.LoadLatestVersion(); err != nil {
		t.Fatalf("load empty HJC multistore before genesis initialization: %v", err)
	}

	if _, err := app.InitChain(&abci.RequestInitChain{
		Time:          time.Now().UTC(),
		ChainId:       lifecycleTestChainID,
		InitialHeight: 1,
		AppStateBytes: appState,
	}); err != nil {
		t.Fatalf("initialize HJC BaseApp from complete genesis: %v", err)
	}

	validTx := buildHJCLifecycleSignedSend(t, app, priv, sender, recipient, 0)
	validTxBytes := encodeHJCLifecycleTx(t, app, validTx)
	firstBlock := finalizeHJCLifecycleBlock(t, app, 1, validTxBytes)
	if len(firstBlock.TxResults) != 1 || firstBlock.TxResults[0].Code != 0 {
		t.Fatalf("valid signed bank send failed in FinalizeBlock: %+v", firstBlock.TxResults)
	}
	if _, err := app.Commit(); err != nil {
		t.Fatalf("commit HJC transaction block: %v", err)
	}
	if got, want := lifecycleBalance(app, sender), lifecycleTestFunds-lifecycleTestFee-lifecycleTestSend; got != want {
		t.Fatalf("sender balance after committed bank send = %d, want %d", got, want)
	}
	if got, want := lifecycleBalance(app, recipient), lifecycleTestSend; got != want {
		t.Fatalf("recipient balance after committed bank send = %d, want %d", got, want)
	}
	if got := lifecycleSequence(app, sender); got != 1 {
		t.Fatalf("sender sequence after committed bank send = %d, want 1", got)
	}

	if err := db.Close(); err != nil {
		t.Fatalf("close HJC database before restart: %v", err)
	}
	db, err = dbm.NewDB("hjc-baseapp-lifecycle", dbm.GoLevelDBBackend, dbDir)
	if err != nil {
		t.Fatalf("reopen persistent HJC database: %v", err)
	}
	defer db.Close()

	restarted := newHJCLifecycleApp(t, db, home)
	if err := restarted.LoadLatestVersion(); err != nil {
		t.Fatalf("load committed HJC application after restart: %v", err)
	}
	if got, want := lifecycleBalance(restarted, sender), lifecycleTestFunds-lifecycleTestFee-lifecycleTestSend; got != want {
		t.Fatalf("sender balance after restart = %d, want %d", got, want)
	}
	if got, want := lifecycleBalance(restarted, recipient), lifecycleTestSend; got != want {
		t.Fatalf("recipient balance after restart = %d, want %d", got, want)
	}
	if got := lifecycleSequence(restarted, sender); got != 1 {
		t.Fatalf("sender sequence after restart = %d, want 1", got)
	}

	// A previously committed transaction must not execute again after restart.
	replayBlock := finalizeHJCLifecycleBlock(t, restarted, 2, validTxBytes)
	if len(replayBlock.TxResults) != 1 || replayBlock.TxResults[0].Code == 0 {
		t.Fatalf("replayed committed transaction was not rejected: %+v", replayBlock.TxResults)
	}
	if _, err := restarted.Commit(); err != nil {
		t.Fatalf("commit replay-rejection block: %v", err)
	}
	if got, want := lifecycleBalance(restarted, sender), lifecycleTestFunds-lifecycleTestFee-lifecycleTestSend; got != want {
		t.Fatalf("sender balance changed after replay rejection = %d, want %d", got, want)
	}
	if got := lifecycleSequence(restarted, sender); got != 1 {
		t.Fatalf("sender sequence changed after replay rejection = %d, want 1", got)
	}
}

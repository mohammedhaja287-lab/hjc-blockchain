package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/client/tx"
	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	cryptotypes "github.com/cosmos/cosmos-sdk/crypto/types"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/tx/signing"
	authsigning "github.com/cosmos/cosmos-sdk/x/auth/signing"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
	"github.com/spf13/viper"
)

// hjcAnteSecurityFixture exercises the exact ante handler installed by
// NewHJCApp, backed by the production HJC account and restricted bank keepers.
type hjcAnteSecurityFixture struct {
	app           *HJCApp
	ctx           sdk.Context
	sender        sdk.AccAddress
	recipient     sdk.AccAddress
	priv          cryptotypes.PrivKey
	accountNumber uint64
	initialFunds  int64
}

func newHJCAnteSecurityFixture(t *testing.T) *hjcAnteSecurityFixture {
	t.Helper()

	home := t.TempDir()
	opts := viper.New()
	opts.Set("home", home)
	hjc, err := NewHJCApp(log.NewNopLogger(), dbm.NewMemDB(), opts, home, nil)
	if err != nil {
		t.Fatalf("construct production HJC application: %v", err)
	}

	ctx := testutil.DefaultContextWithKeys(hjc.StoreKeys, nil, nil).
		WithChainID("hjc-ante-security-test").
		WithBlockHeight(1).
		WithIsCheckTx(false)

	if err := hjc.AccountKeeper.Params.Set(ctx, authtypes.DefaultParams()); err != nil {
		t.Fatalf("initialize auth parameters: %v", err)
	}
	hjc.AccountKeeper.SetModuleAccount(ctx, authtypes.NewEmptyModuleAccount(authtypes.FeeCollectorName))

	priv := secp256k1.GenPrivKey()
	sender := sdk.AccAddress(priv.PubKey().Address())
	recipient := sdk.AccAddress(make([]byte, 20))
	accountNumber := uint64(7)

	senderAccount := hjc.AccountKeeper.NewAccountWithAddress(ctx, sender)
	if err := senderAccount.SetAccountNumber(accountNumber); err != nil {
		t.Fatalf("set sender account number: %v", err)
	}
	hjc.AccountKeeper.SetAccount(ctx, senderAccount)

	recipientAccount := hjc.AccountKeeper.NewAccountWithAddress(ctx, recipient)
	if err := recipientAccount.SetAccountNumber(accountNumber + 1); err != nil {
		t.Fatalf("set recipient account number: %v", err)
	}
	hjc.AccountKeeper.SetAccount(ctx, recipientAccount)

	const initialFunds int64 = 1_000_000
	initial := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, initialFunds))
	hjc.BankKeeper.InitGenesis(ctx, &banktypes.GenesisState{
		Params: banktypes.DefaultParams(),
		Balances: []banktypes.Balance{{
			Address: sender.String(),
			Coins:   initial,
		}},
		Supply: initial,
	})

	return &hjcAnteSecurityFixture{
		app:           hjc,
		ctx:           ctx,
		sender:        sender,
		recipient:     recipient,
		priv:          priv,
		accountNumber: accountNumber,
		initialFunds:  initialFunds,
	}
}

func (f *hjcAnteSecurityFixture) signedBankSend(
	t *testing.T,
	signingKey cryptotypes.PrivKey,
	sequence uint64,
	chainID string,
	fee sdk.Coins,
	gasLimit uint64,
) sdk.Tx {
	t.Helper()

	builder := f.app.Encoding.TxConfig.NewTxBuilder()
	if err := builder.SetMsgs(banktypes.NewMsgSend(
		f.sender,
		f.recipient,
		sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1)),
	)); err != nil {
		t.Fatalf("set HJC bank-send message: %v", err)
	}
	builder.SetFeeAmount(fee)
	builder.SetGasLimit(gasLimit)

	mode := signing.SignMode_SIGN_MODE_DIRECT
	emptySignature := signing.SignatureV2{
		PubKey: signingKey.PubKey(),
		Data: &signing.SingleSignatureData{
			SignMode: mode,
		},
		Sequence: sequence,
	}
	if err := builder.SetSignatures(emptySignature); err != nil {
		t.Fatalf("set initial signer information: %v", err)
	}

	signerData := authsigning.SignerData{
		Address:       f.sender.String(),
		ChainID:       chainID,
		AccountNumber: f.accountNumber,
		Sequence:      sequence,
		PubKey:        signingKey.PubKey(),
	}
	signature, err := tx.SignWithPrivKey(
		f.ctx,
		mode,
		signerData,
		builder,
		signingKey,
		f.app.Encoding.TxConfig,
		sequence,
	)
	if err != nil {
		t.Fatalf("sign HJC bank-send transaction: %v", err)
	}
	if err := builder.SetSignatures(signature); err != nil {
		t.Fatalf("set transaction signature: %v", err)
	}
	return builder.GetTx()
}

// runAnte executes the installed HJC ante chain against a cache context. As in
// BaseApp, failed ante execution discards all fee, pubkey, and sequence writes.
func (f *hjcAnteSecurityFixture) runAnte(t *testing.T, tx sdk.Tx) error {
	t.Helper()

	txBytes, err := f.app.Encoding.TxConfig.TxEncoder()(tx)
	if err != nil {
		t.Fatalf("encode HJC transaction: %v", err)
	}
	cacheCtx, write := f.ctx.CacheContext()
	cacheCtx = cacheCtx.WithTxBytes(txBytes)
	if _, err := f.app.AnteHandler()(cacheCtx, tx, false); err != nil {
		return err
	}
	write()
	return nil
}

func (f *hjcAnteSecurityFixture) senderBalance() int64 {
	return f.app.BankKeeper.GetBalance(f.ctx, f.sender, BaseDenom).Amount.Int64()
}

func (f *hjcAnteSecurityFixture) senderSequence() uint64 {
	return f.app.AccountKeeper.GetAccount(f.ctx, f.sender).GetSequence()
}

func TestHJCAAnteHandlerAcceptsValidSignedBankSend(t *testing.T) {
	f := newHJCAnteSecurityFixture(t)
	fee := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 10))
	tx := f.signedBankSend(t, f.priv, 0, f.ctx.ChainID(), fee, 200000)

	if err := f.runAnte(t, tx); err != nil {
		t.Fatalf("valid signed HJC transaction rejected: %v", err)
	}
	if got := f.senderSequence(); got != 1 {
		t.Fatalf("sender sequence after accepted transaction = %d, want 1", got)
	}
	if got := f.senderBalance(); got != f.initialFunds-10 {
		t.Fatalf("sender balance after ante fee deduction = %d, want %d", got, f.initialFunds-10)
	}
}

func TestHJCAAnteHandlerRejectsTamperedSignatureWithoutStateChanges(t *testing.T) {
	f := newHJCAnteSecurityFixture(t)
	fee := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 10))
	tx := f.signedBankSend(t, f.priv, 0, f.ctx.ChainID(), fee, 200000)
	sigTx, ok := tx.(authsigning.SigVerifiableTx)
	if !ok {
		t.Fatalf("encoded SDK transaction %T does not expose signatures", tx)
	}
	signatures, err := sigTx.GetSignaturesV2()
	if err != nil {
		t.Fatalf("read transaction signatures: %v", err)
	}
	single, ok := signatures[0].Data.(*signing.SingleSignatureData)
	if !ok || len(single.Signature) == 0 {
		t.Fatal("expected one non-empty direct signature")
	}
	single.Signature[0] ^= 0xff

	builder := f.app.Encoding.TxConfig.NewTxBuilder()
	if err := builder.SetMsgs(banktypes.NewMsgSend(
		f.sender, f.recipient, sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 1)),
	)); err != nil {
		t.Fatalf("set message for tampered transaction: %v", err)
	}
	builder.SetFeeAmount(fee)
	builder.SetGasLimit(200000)
	if err := builder.SetSignatures(signatures...); err != nil {
		t.Fatalf("set tampered signature: %v", err)
	}
	if err := f.runAnte(t, builder.GetTx()); err == nil {
		t.Fatal("tampered transaction signature was accepted")
	}
	if got := f.senderSequence(); got != 0 {
		t.Fatalf("sequence changed after rejected signature: %d", got)
	}
	if got := f.senderBalance(); got != f.initialFunds {
		t.Fatalf("balance changed after rejected signature: %d", got)
	}
}

func TestHJCAAnteHandlerRejectsWrongSigningKeyWithoutStateChanges(t *testing.T) {
	f := newHJCAnteSecurityFixture(t)
	wrongKey := secp256k1.GenPrivKey()
	fee := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 10))
	tx := f.signedBankSend(t, wrongKey, 0, f.ctx.ChainID(), fee, 200000)

	if err := f.runAnte(t, tx); err == nil {
		t.Fatal("transaction signed by a key unrelated to the sender was accepted")
	}
	if got := f.senderSequence(); got != 0 {
		t.Fatalf("sequence changed after wrong-key rejection: %d", got)
	}
	if got := f.senderBalance(); got != f.initialFunds {
		t.Fatalf("balance changed after wrong-key rejection: %d", got)
	}
}

func TestHJCAAnteHandlerRejectsFutureSequenceWithoutStateChanges(t *testing.T) {
	f := newHJCAnteSecurityFixture(t)
	fee := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 10))
	tx := f.signedBankSend(t, f.priv, 1, f.ctx.ChainID(), fee, 200000)

	if err := f.runAnte(t, tx); err == nil {
		t.Fatal("transaction with a future sequence was accepted")
	}
	if got := f.senderSequence(); got != 0 {
		t.Fatalf("sequence changed after future-sequence rejection: %d", got)
	}
	if got := f.senderBalance(); got != f.initialFunds {
		t.Fatalf("balance changed after sequence rejection: %d", got)
	}
}

func TestHJCAAnteHandlerRejectsWrongChainIDWithoutStateChanges(t *testing.T) {
	f := newHJCAnteSecurityFixture(t)
	fee := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 10))
	tx := f.signedBankSend(t, f.priv, 0, "attacker-chain", fee, 200000)

	if err := f.runAnte(t, tx); err == nil {
		t.Fatal("transaction signed for another chain ID was accepted")
	}
	if got := f.senderSequence(); got != 0 {
		t.Fatalf("sequence changed after wrong-chain rejection: %d", got)
	}
	if got := f.senderBalance(); got != f.initialFunds {
		t.Fatalf("balance changed after wrong-chain rejection: %d", got)
	}
}

func TestHJCAAnteHandlerRejectsInsufficientFeeWithoutStateChanges(t *testing.T) {
	f := newHJCAnteSecurityFixture(t)
	fee := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, f.initialFunds+1))
	tx := f.signedBankSend(t, f.priv, 0, f.ctx.ChainID(), fee, 200000)

	if err := f.runAnte(t, tx); err == nil {
		t.Fatal("transaction with fees exceeding the sender balance was accepted")
	}
	if got := f.senderSequence(); got != 0 {
		t.Fatalf("sequence changed after insufficient-fee rejection: %d", got)
	}
	if got := f.senderBalance(); got != f.initialFunds {
		t.Fatalf("balance changed after insufficient-fee rejection: %d", got)
	}
}

func TestHJCAAnteHandlerRejectsReplayedTransaction(t *testing.T) {
	f := newHJCAnteSecurityFixture(t)
	fee := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 10))
	tx := f.signedBankSend(t, f.priv, 0, f.ctx.ChainID(), fee, 200000)

	if err := f.runAnte(t, tx); err != nil {
		t.Fatalf("first valid transaction rejected: %v", err)
	}
	if err := f.runAnte(t, tx); err == nil {
		t.Fatal("replayed transaction with an already-consumed sequence was accepted")
	}
	if got := f.senderSequence(); got != 1 {
		t.Fatalf("sequence after replay attempt = %d, want 1", got)
	}
	if got := f.senderBalance(); got != f.initialFunds-10 {
		t.Fatalf("balance after replay attempt = %d, want %d", got, f.initialFunds-10)
	}
}

func TestHJCAAnteHandlerRejectsSignatureGasExhaustion(t *testing.T) {
	f := newHJCAnteSecurityFixture(t)
	fee := sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, 10))
	tx := f.signedBankSend(t, f.priv, 0, f.ctx.ChainID(), fee, 1)

	if err := f.runAnte(t, tx); err == nil {
		t.Fatal("transaction exceeding its signature-verification gas limit was accepted")
	}
	if got := f.senderSequence(); got != 0 {
		t.Fatalf("sequence changed after gas exhaustion: %d", got)
	}
	if got := f.senderBalance(); got != f.initialFunds {
		t.Fatalf("balance changed after gas exhaustion: %d", got)
	}
}

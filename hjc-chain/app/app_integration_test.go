package app

import (
	"strings"
	"testing"
	"time"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/testutil"
	sdkante "github.com/cosmos/cosmos-sdk/x/auth/ante"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/spf13/viper"
	protov2 "google.golang.org/protobuf/proto"
)

// malformedAnteTx deliberately implements the basic SDK transaction interfaces
// but not authsigning.SigVerifiableTx. The production ante chain must reject it
// before fee deduction or signer/account mutation.
type malformedAnteTx struct{}

func (malformedAnteTx) GetMsgs() []sdk.Msg                    { return nil }
func (malformedAnteTx) GetMsgsV2() ([]protov2.Message, error) { return nil, nil }
func (malformedAnteTx) ValidateBasic() error                  { return nil }
func (malformedAnteTx) GetTimeoutHeight() uint64              { return 0 }
func (malformedAnteTx) GetTimeoutTimeStamp() time.Time        { return time.Time{} }
func (malformedAnteTx) GetMemo() string                       { return "" }
func (malformedAnteTx) GetGas() uint64                        { return 0 }
func (malformedAnteTx) GetFee() sdk.Coins                     { return nil }
func (malformedAnteTx) FeePayer() []byte                      { return nil }
func (malformedAnteTx) FeeGranter() []byte                    { return nil }

func TestNewHJCAppConstructsCompleteApplication(t *testing.T) {
	opts := viper.New()
	opts.Set("home", t.TempDir())

	hjc, err := NewHJCApp(
		log.NewNopLogger(),
		dbm.NewMemDB(),
		opts,
		t.TempDir(),
		nil,
	)
	if err != nil {
		t.Fatalf("construct complete HJC application: %v", err)
	}
	if hjc.BaseApp == nil {
		t.Fatal("BaseApp was not constructed")
	}
	if hjc.moduleManager == nil {
		t.Fatal("module manager was not initialized")
	}
	if hjc.configurator == nil {
		t.Fatal("module services were not configured")
	}
	if hjc.AnteHandler() == nil {
		t.Fatal("SDK ante handler was not installed; transactions would bypass HJC authentication and fee checks")
	}
	if hjc.StakingKeeper == nil || hjc.upgradeKeeper == nil {
		t.Fatal("required module keepers were not initialized")
	}
}

func TestHJCSetPubKeyAnteDecoratorRejectsNonSignableTransactionType(t *testing.T) {
	opts := viper.New()
	opts.Set("home", t.TempDir())
	hjc, err := NewHJCApp(log.NewNopLogger(), dbm.NewMemDB(), opts, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("construct HJC application: %v", err)
	}

	ctx := testutil.DefaultContextWithKeys(NewHJCStoreKeys(), nil, nil)
	_, err = sdkante.NewSetPubKeyDecorator(hjc.AccountKeeper).AnteHandle(ctx, malformedAnteTx{}, false, func(ctx sdk.Context, tx sdk.Tx, simulate bool) (sdk.Context, error) {
		t.Fatal("non-signable transaction reached the next ante decorator")
		return ctx, nil
	})
	if err == nil || !strings.Contains(err.Error(), "invalid tx type") {
		t.Fatalf("expected SDK ante handler to reject a transaction without signature-verification support, got %v", err)
	}
}

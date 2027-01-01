package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/viper"
)

func TestNewHJCAppConstructsCompleteApplication(t *testing.T) {
	ConfigureSDKAddressPrefixes()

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
	if hjc.ModuleManager == nil {
		t.Fatal("module manager was not initialized")
	}
	if hjc.Configurator == nil {
		t.Fatal("module services were not configured")
	}
	if hjc.StakingKeeper == nil || hjc.UpgradeKeeper == nil {
		t.Fatal("required module keepers were not initialized")
	}
	if hjc.BankKeeper.GetSupply == nil {
		t.Fatal("bank keeper supply reader is unavailable")
	}
}

package app

import (
	"testing"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/viper"
)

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

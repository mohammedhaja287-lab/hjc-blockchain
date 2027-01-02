package app

import (
	"context"
	"strings"
	"testing"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/spf13/viper"

	"github.com/cosmos/cosmos-sdk/types/module"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

type testHJCUpgradeRegistrar struct {
	handlers map[string]upgradetypes.UpgradeHandler
}

func newTestHJCUpgradeRegistrar() *testHJCUpgradeRegistrar {
	return &testHJCUpgradeRegistrar{handlers: make(map[string]upgradetypes.UpgradeHandler)}
}

func (r *testHJCUpgradeRegistrar) SetUpgradeHandler(name string, handler upgradetypes.UpgradeHandler) {
	r.handlers[name] = handler
}

func (r *testHJCUpgradeRegistrar) HasHandler(name string) bool {
	return r.handlers[name] != nil
}

func validTestHJCUpgradeHandler(context.Context, upgradetypes.Plan, module.VersionMap) (module.VersionMap, error) {
	return module.VersionMap{}, nil
}

func TestRegisterHJCUpgradeHandlerAcceptsExactName(t *testing.T) {
	registrar := newTestHJCUpgradeRegistrar()
	const planName = "approved-release-plan"

	if err := RegisterHJCUpgradeHandler(registrar, planName, validTestHJCUpgradeHandler); err != nil {
		t.Fatalf("register valid handler: %v", err)
	}
	if !registrar.HasHandler(planName) {
		t.Fatal("handler was not registered under the exact plan name")
	}
	if registrar.HasHandler("another-plan-name") {
		t.Fatal("handler was registered under an unexpected name")
	}
}

func TestRegisterHJCUpgradeHandlerRejectsInvalidInputs(t *testing.T) {
	tests := []struct {
		name      string
		registrar HJCUpgradeHandlerRegistrar
		planName  string
		handler   upgradetypes.UpgradeHandler
		want      string
	}{
		{name: "nil registrar", registrar: nil, planName: "approved", handler: validTestHJCUpgradeHandler, want: "registrar is required"},
		{name: "empty name", registrar: newTestHJCUpgradeRegistrar(), planName: "", handler: validTestHJCUpgradeHandler, want: "plan name"},
		{name: "whitespace name", registrar: newTestHJCUpgradeRegistrar(), planName: " approved ", handler: validTestHJCUpgradeHandler, want: "plan name"},
		{name: "nil handler", registrar: newTestHJCUpgradeRegistrar(), planName: "approved", handler: nil, want: "handler"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := RegisterHJCUpgradeHandler(tt.registrar, tt.planName, tt.handler)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("expected error containing %q, got %v", tt.want, err)
			}
		})
	}
}

func TestRegisterHJCUpgradeHandlerRejectsDuplicateWithoutReplacing(t *testing.T) {
	registrar := newTestHJCUpgradeRegistrar()
	original := validTestHJCUpgradeHandler
	registrar.SetUpgradeHandler("approved", original)

	err := RegisterHJCUpgradeHandler(registrar, "approved", func(context.Context, upgradetypes.Plan, module.VersionMap) (module.VersionMap, error) {
		return nil, nil
	})
	if err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("expected duplicate handler error, got %v", err)
	}
	if !registrar.HasHandler("approved") {
		t.Fatal("original handler must remain registered")
	}
}

func TestNewHJCModuleMigrationHandlerRejectsMissingDependencies(t *testing.T) {
	handler := NewHJCModuleMigrationHandler(nil, nil)
	_, err := handler(context.Background(), upgradetypes.Plan{}, module.VersionMap{"auth": 1})
	if err == nil || !strings.Contains(err.Error(), "module manager is required") {
		t.Fatalf("expected missing module manager error, got %v", err)
	}

	handler = NewHJCModuleMigrationHandler(&module.Manager{}, nil)
	_, err = handler(context.Background(), upgradetypes.Plan{}, module.VersionMap{"auth": 1})
	if err == nil || !strings.Contains(err.Error(), "configurator is required") {
		t.Fatalf("expected missing configurator error, got %v", err)
	}
}

func TestHJCAppRegistersUpgradeHandlerWithRealSDKKeeper(t *testing.T) {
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
		t.Fatalf("construct HJC application: %v", err)
	}
	if hjc.UpgradeKeeper == nil {
		t.Fatal("real SDK UpgradeKeeper was not initialized")
	}

	const planName = "test-approved-plan"
	if err := hjc.RegisterHJCUpgradeHandler(planName, validTestHJCUpgradeHandler); err != nil {
		t.Fatalf("register handler with real SDK keeper: %v", err)
	}
	if !hjc.UpgradeKeeper.HasHandler(planName) {
		t.Fatal("real SDK UpgradeKeeper does not contain the exact registered plan name")
	}
	if err := hjc.RegisterHJCUpgradeHandler(planName, validTestHJCUpgradeHandler); err == nil {
		t.Fatal("duplicate registration on real SDK UpgradeKeeper must fail")
	}
}

func TestHJCAppRegistersGuardedHandlerWithLiveBankKeeper(t *testing.T) {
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
		t.Fatalf("construct HJC application: %v", err)
	}
	if hjc.BankKeeper == nil {
		t.Fatal("HJC BankKeeper was not initialized")
	}
	if hjc.ModuleManager == nil || hjc.Configurator == nil || hjc.UpgradeKeeper == nil {
		t.Fatal("HJC migration dependencies were not initialized")
	}

	const planName = "test-guarded-supply-plan"
	if err := hjc.RegisterGuardedHJCUpgradeHandler(planName); err != nil {
		t.Fatalf("register guarded handler with live HJC BankKeeper: %v", err)
	}
	if !hjc.UpgradeKeeper.HasHandler(planName) {
		t.Fatal("real SDK UpgradeKeeper does not contain guarded handler")
	}
	if err := hjc.RegisterGuardedHJCUpgradeHandler(planName); err == nil {
		t.Fatal("duplicate guarded handler registration must fail")
	}
}

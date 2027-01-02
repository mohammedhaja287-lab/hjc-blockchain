package app

import (
	"context"
	"strings"
	"testing"

	"cosmossdk.io/log/v2"
	abci "github.com/cometbft/cometbft/abci/types"
	dbm "github.com/cosmos/cosmos-db"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	genutilmodule "github.com/cosmos/cosmos-sdk/x/genutil"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
	"github.com/spf13/viper"
)

// impersonatingHJCModule deliberately claims an approved SDK module name
// without using the corresponding Cosmos SDK implementation.
type impersonatingHJCModule struct {
	module.AppModule
}

func (impersonatingHJCModule) Name() string { return "auth" }

func TestValidateHJCModuleImplementationRejectsNameImpersonation(t *testing.T) {
	err := validateHJCModuleImplementation("auth", impersonatingHJCModule{})
	if err == nil {
		t.Fatal("expected a module with an impersonated approved name to be rejected")
	}
	if !strings.Contains(err.Error(), "unapproved implementation") {
		t.Fatalf("unexpected error for impersonated module: %v", err)
	}
}

func TestValidateHJCModuleImplementationRejectsUnknownName(t *testing.T) {
	err := validateHJCModuleImplementation("custom-supply-module", impersonatingHJCModule{})
	if err == nil {
		t.Fatal("expected an unapproved module name to be rejected")
	}
	if !strings.Contains(err.Error(), "unapproved HJC SDK module") {
		t.Fatalf("unexpected error for unapproved module: %v", err)
	}
}

func TestValidateHJCModuleImplementationAcceptsReviewedGenutilWrapper(t *testing.T) {
	genutil := module.NewGenesisOnlyAppModule(genutilmodule.AppModule{})
	if err := validateHJCModuleImplementation("genutil", genutil); err != nil {
		t.Fatalf("expected the reviewed SDK genutil wrapper to pass: %v", err)
	}
}

func TestHJCRejectsModuleManagerMutationBeforeConsensusExecution(t *testing.T) {
	opts := viper.New()
	opts.Set("home", t.TempDir())
	hjc, err := NewHJCApp(log.NewNopLogger(), dbm.NewMemDB(), opts, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("construct HJC application: %v", err)
	}

	// The SDK exposes Manager.Modules. Simulate replacement after the initial
	// constructor and service-registration checks have already passed.
	hjc.ModuleManager.Modules["auth"] = impersonatingHJCModule{}

	if err := validateHJCModuleManager(hjc.ModuleManager); err == nil ||
		!strings.Contains(err.Error(), "unapproved implementation") {
		t.Fatalf("expected mutated module implementation to be rejected, got %v", err)
	}
	if _, err := hjc.ExportAppStateAndValidators(false, nil, nil); err == nil ||
		!strings.Contains(err.Error(), "export module validation failed") {
		t.Fatalf("expected genesis export to reject mutated module manager, got %v", err)
	}

	if _, err := hjc.BeginBlocker(sdk.Context{}); err == nil ||
		!strings.Contains(err.Error(), "BeginBlock module validation failed") {
		t.Fatalf("expected BeginBlock to reject mutated module manager, got %v", err)
	}

	migration := NewHJCModuleMigrationHandler(hjc.ModuleManager, hjc.Configurator)
	if _, err := migration(context.Background(), upgradetypes.Plan{}, hjc.ModuleManager.GetVersionMap()); err == nil ||
		!strings.Contains(err.Error(), "migration module validation failed") {
		t.Fatalf("expected migration handler to reject mutated module manager, got %v", err)
	}

	initChainer := NewHJCInitChainer(hjc.Encoding.Codec, hjc.ModuleManager, hjc.UpgradeKeeper)
	if _, err := initChainer(sdk.Context{}, &abci.RequestInitChain{}); err == nil ||
		!strings.Contains(err.Error(), "InitGenesis module validation failed") {
		t.Fatalf("expected InitGenesis to reject mutated module manager, got %v", err)
	}
}


func TestHJCRejectsModuleLifecycleOrderMutation(t *testing.T) {
	opts := viper.New()
	opts.Set("home", t.TempDir())
	hjc, err := NewHJCApp(log.NewNopLogger(), dbm.NewMemDB(), opts, t.TempDir(), nil)
	if err != nil {
		t.Fatalf("construct HJC application: %v", err)
	}

	hjc.ModuleManager.OrderBeginBlockers[0] = "auth"
	if err := validateHJCModuleManager(hjc.ModuleManager); err == nil ||
		!strings.Contains(err.Error(), "begin-block module order was modified") {
		t.Fatalf("expected modified begin-block order to be rejected, got %v", err)
	}
	if _, err := hjc.BeginBlocker(sdk.Context{}); err == nil ||
		!strings.Contains(err.Error(), "BeginBlock module validation failed") {
		t.Fatalf("expected BeginBlock to reject modified module order, got %v", err)
	}
}

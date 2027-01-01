package app

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	abci "github.com/cometbft/cometbft/abci/types"
	"github.com/cosmos/cosmos-sdk/codec"
	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	banktypes "github.com/cosmos/cosmos-sdk/x/bank/types"
)

type initTestModuleManager struct {
	initCalled   bool
	genesisState map[string]json.RawMessage
}

func (m *initTestModuleManager) GetVersionMap() module.VersionMap {
	return map[string]uint64{"auth": 1}
}

func (m *initTestModuleManager) InitGenesis(_ sdk.Context, _ codec.JSONCodec, genesisState map[string]json.RawMessage) (*abci.ResponseInitChain, error) {
	m.initCalled = true
	m.genesisState = genesisState
	return &abci.ResponseInitChain{}, nil
}

type initTestUpgradeKeeper struct {
	called bool
}

func (k *initTestUpgradeKeeper) SetModuleVersionMap(_ context.Context, _ module.VersionMap) error {
	k.called = true
	return nil
}

func TestHJCInitChainerRejectsOverSupplyBeforeModuleInitialization(t *testing.T) {
	bankGenesis := banktypes.DefaultGenesisState()
	bankGenesis.Balances = []banktypes.Balance{{
		Address: sdk.AccAddress(make([]byte, 20)).String(),
		Coins:   sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits+1)),
	}}
	bankGenesis.Supply = sdk.NewCoins(sdk.NewInt64Coin(BaseDenom, MaxSupplyBaseUnits+1))
	rawBankGenesis, err := json.Marshal(bankGenesis)
	if err != nil {
		t.Fatalf("marshal bank genesis: %v", err)
	}
	genesisState := defaultHJCGenesisState(t)
	genesisState[banktypes.ModuleName] = rawBankGenesis
	appState, err := json.Marshal(genesisState)
	if err != nil {
		t.Fatalf("marshal app genesis: %v", err)
	}

	modules := &initTestModuleManager{}
	upgrades := &initTestUpgradeKeeper{}
	initChainer := NewHJCInitChainer(nil, modules, upgrades)
	_, err = initChainer(sdk.Context{}, &abci.RequestInitChain{AppStateBytes: appState})
	if err == nil || !strings.Contains(err.Error(), "exceeds maximum") {
		t.Fatalf("expected HJC supply-cap rejection, got %v", err)
	}
	if upgrades.called {
		t.Fatal("module version map was written before genesis validation")
	}
	if modules.initCalled {
		t.Fatal("module genesis ran before genesis validation")
	}
}

func TestHJCInitChainerRejectsNilRequest(t *testing.T) {
	initChainer := NewHJCInitChainer(nil, &initTestModuleManager{}, &initTestUpgradeKeeper{})
	if _, err := initChainer(sdk.Context{}, nil); err == nil {
		t.Fatal("expected nil init-chain request to be rejected")
	}
}

func TestHJCInitChainerInitializesModulesAfterValidGenesis(t *testing.T) {
	bankGenesis := banktypes.DefaultGenesisState()
	rawBankGenesis, err := json.Marshal(bankGenesis)
	if err != nil {
		t.Fatalf("marshal default bank genesis: %v", err)
	}
	genesisState := defaultHJCGenesisState(t)
	genesisState[banktypes.ModuleName] = rawBankGenesis
	appState, err := json.Marshal(genesisState)
	if err != nil {
		t.Fatalf("marshal app genesis: %v", err)
	}

	modules := &initTestModuleManager{}
	upgrades := &initTestUpgradeKeeper{}
	appCodec := codec.NewProtoCodec(codectypes.NewInterfaceRegistry())
	initChainer := NewHJCInitChainer(appCodec, modules, upgrades)
	if _, err := initChainer(sdk.Context{}, &abci.RequestInitChain{AppStateBytes: appState}); err != nil {
		t.Fatalf("valid HJC genesis rejected: %v", err)
	}
	if !upgrades.called {
		t.Fatal("module version map was not written for valid genesis")
	}
	if !modules.initCalled {
		t.Fatal("module genesis was not executed for valid genesis")
	}

	var initializedBankGenesis banktypes.GenesisState
	if err := json.Unmarshal(modules.genesisState[banktypes.ModuleName], &initializedBankGenesis); err != nil {
		t.Fatalf("decode initialized bank genesis: %v", err)
	}
	if len(initializedBankGenesis.DenomMetadata) != 1 {
		t.Fatalf("got %d bank denomination metadata entries, want exactly one HJC entry", len(initializedBankGenesis.DenomMetadata))
	}
	if len(initializedBankGenesis.DenomMetadata[0].DenomUnits) != 2 ||
		initializedBankGenesis.DenomMetadata[0].Base != BaseDenom ||
		initializedBankGenesis.DenomMetadata[0].Display != DisplayDenom ||
		initializedBankGenesis.DenomMetadata[0].DenomUnits[1].Exponent != DisplayDenomExponent {
		t.Fatalf("unexpected HJC denomination metadata in InitGenesis: %+v", initializedBankGenesis.DenomMetadata[0])
	}
}

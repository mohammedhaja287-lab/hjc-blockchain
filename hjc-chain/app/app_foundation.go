package app

import (
	"fmt"

	"cosmossdk.io/log/v2"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/baseapp"
	"github.com/cosmos/cosmos-sdk/runtime"
	"github.com/cosmos/cosmos-sdk/server/types"
	storetypes "github.com/cosmos/cosmos-sdk/store/v2/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	authkeeper "github.com/cosmos/cosmos-sdk/x/auth/keeper"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	authzkeeper "github.com/cosmos/cosmos-sdk/x/authz/keeper"
	bankkeeper "github.com/cosmos/cosmos-sdk/x/bank/keeper"
	consensuskeeper "github.com/cosmos/cosmos-sdk/x/consensus/keeper"
	consensustypes "github.com/cosmos/cosmos-sdk/x/consensus/types"
	distrkeeper "github.com/cosmos/cosmos-sdk/x/distribution/keeper"
	evidencekeeper "github.com/cosmos/cosmos-sdk/x/evidence/keeper"
	feegrantkeeper "github.com/cosmos/cosmos-sdk/x/feegrant/keeper"
	govkeeper "github.com/cosmos/cosmos-sdk/x/gov/keeper"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
	slashingkeeper "github.com/cosmos/cosmos-sdk/x/slashing/keeper"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	upgradekeeper "github.com/cosmos/cosmos-sdk/x/upgrade/keeper"
)

// HJCApp is the complete in-process HJC SDK application. It owns one BaseApp,
// shared encoding and store keys, core and module keepers, the module manager,
// service configurator, and installed lifecycle handlers.
type HJCApp struct {
	*baseapp.BaseApp
	Encoding              EncodingConfig
	StoreKeys             map[string]*storetypes.KVStoreKey
	AccountKeeper         authkeeper.AccountKeeper
	BankKeeper            bankkeeper.BaseKeeper
	ConsensusParamsKeeper consensuskeeper.Keeper
	StakingKeeper         *stakingkeeper.Keeper
	SlashingKeeper        slashingkeeper.Keeper
	MintKeeper            mintkeeper.Keeper
	DistributionKeeper    distrkeeper.Keeper
	GovKeeper             govkeeper.Keeper
	upgradeKeeper         *upgradekeeper.Keeper
	EvidenceKeeper        evidencekeeper.Keeper
	FeeGrantKeeper        feegrantkeeper.Keeper
	AuthzKeeper           authzkeeper.Keeper
	bankSupplyReader      HJCBankSupplyReader
	nativeStakingKeeper   *stakingkeeper.Keeper
	nativeMintKeeper      mintkeeper.Keeper
	moduleManager         *module.Manager
	BasicModuleManager    module.BasicManager
	configurator           module.Configurator
}

// NewHJCAppFoundation creates a consistent BaseApp + core-keeper foundation.
// ConfigureSDKAddressPrefixes must be called before this function. All modules
// must use the BankKeeper returned here, especially any module that can mint.
func newHJCAppFoundation(
	logger log.Logger,
	db dbm.DB,
	appOpts types.AppOptions,
	baseAppOptions ...func(*baseapp.BaseApp),
) (*HJCApp, error) {
	baseApp, encoding, keys, err := newHJCBaseAppWithEncoding(
		logger, db, appOpts, baseAppOptions...,
	)
	if err != nil {
		return nil, err
	}

	core, err := NewHJCCoreKeepers(encoding.Codec, keys, logger)
	if err != nil {
		return nil, fmt.Errorf("construct HJC core keepers: %w", err)
	}

	consensusKeeper := consensuskeeper.NewKeeper(
		encoding.Codec,
		runtime.NewKVStoreService(keys[consensustypes.StoreKey]),
		authtypes.NewModuleAddress(govtypes.ModuleName).String(),
		runtime.EventService{},
	)
	baseApp.SetParamStore(consensusKeeper.ParamsStore)

	return &HJCApp{
		BaseApp:               baseApp,
		Encoding:              encoding,
		StoreKeys:             keys,
		AccountKeeper:         core.AccountKeeper,
		BankKeeper:            core.BankKeeper,
		ConsensusParamsKeeper: consensusKeeper,
		bankSupplyReader:      core.BankKeeper,
	}, nil
}

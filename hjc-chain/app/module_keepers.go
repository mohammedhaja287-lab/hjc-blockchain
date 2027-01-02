package app

import (
	"fmt"

	"github.com/cosmos/cosmos-sdk/runtime"
	sdk "github.com/cosmos/cosmos-sdk/types"
	authcodec "github.com/cosmos/cosmos-sdk/x/auth/codec"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	authzkeeper "github.com/cosmos/cosmos-sdk/x/authz/keeper"
	distrkeeper "github.com/cosmos/cosmos-sdk/x/distribution/keeper"
	distrtypes "github.com/cosmos/cosmos-sdk/x/distribution/types"
	evidencekeeper "github.com/cosmos/cosmos-sdk/x/evidence/keeper"
	evidencetypes "github.com/cosmos/cosmos-sdk/x/evidence/types"
	feegranttypes "github.com/cosmos/cosmos-sdk/x/feegrant"
	feegrantkeeper "github.com/cosmos/cosmos-sdk/x/feegrant/keeper"
	govkeeper "github.com/cosmos/cosmos-sdk/x/gov/keeper"
	govtypes "github.com/cosmos/cosmos-sdk/x/gov/types"
	govv1beta1 "github.com/cosmos/cosmos-sdk/x/gov/types/v1beta1"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	slashingkeeper "github.com/cosmos/cosmos-sdk/x/slashing/keeper"
	slashingtypes "github.com/cosmos/cosmos-sdk/x/slashing/types"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
	upgradekeeper "github.com/cosmos/cosmos-sdk/x/upgrade/keeper"
	upgradetypes "github.com/cosmos/cosmos-sdk/x/upgrade/types"
)

// InitializeHJCModuleKeepers constructs the standard staking, mint,
// distribution, slashing, governance, upgrade, evidence, feegrant, and authz
// keepers. All modules share the HJC bank keeper with its consensus supply cap.
// Call this once after NewHJCAppFoundation and before constructing AppModules.
func (app *HJCApp) initializeHJCModuleKeepers(homePath string, skipUpgradeHeights map[int64]bool) error {
	if app == nil || app.BaseApp == nil {
		return fmt.Errorf("HJC BaseApp foundation is required")
	}
	if app.Encoding.Codec == nil || app.Encoding.LegacyAmino == nil {
		return fmt.Errorf("HJC encoding configuration is incomplete")
	}
	if app.StakingKeeper != nil || app.UpgradeKeeper != nil {
		return fmt.Errorf("HJC module keepers are already initialized")
	}

	requiredKeys := []string{
		stakingtypes.StoreKey, minttypes.StoreKey, distrtypes.StoreKey,
		slashingtypes.StoreKey, govtypes.StoreKey, upgradetypes.StoreKey,
		evidencetypes.StoreKey, feegranttypes.StoreKey, authzkeeper.StoreKey,
	}
	for _, key := range requiredKeys {
		if app.StoreKeys[key] == nil {
			return fmt.Errorf("HJC store key %q is missing", key)
		}
	}

	govAuthority := authtypes.NewModuleAddress(govtypes.ModuleName).String()

	app.StakingKeeper = stakingkeeper.NewKeeper(
		app.Encoding.Codec,
		runtime.NewKVStoreService(app.StoreKeys[stakingtypes.StoreKey]),
		app.AccountKeeper,
		app.BankKeeper,
		govAuthority,
		authcodec.NewBech32Codec(sdk.Bech32PrefixValAddr),
		authcodec.NewBech32Codec(sdk.Bech32PrefixConsAddr),
	)

	app.MintKeeper = mintkeeper.NewKeeper(
		app.Encoding.Codec,
		runtime.NewKVStoreService(app.StoreKeys[minttypes.StoreKey]),
		app.StakingKeeper,
		app.AccountKeeper,
		app.BankKeeper,
		authtypes.FeeCollectorName,
		govAuthority,
		mintkeeper.WithMintFn(HJCNoAutomaticMintFn),
	)
	app.nativeStakingKeeper = app.StakingKeeper
	app.nativeMintKeeper = app.MintKeeper

	app.DistributionKeeper = distrkeeper.NewKeeper(
		app.Encoding.Codec,
		runtime.NewKVStoreService(app.StoreKeys[distrtypes.StoreKey]),
		app.AccountKeeper,
		app.BankKeeper,
		app.StakingKeeper,
		authtypes.FeeCollectorName,
		govAuthority,
	)

	app.SlashingKeeper = slashingkeeper.NewKeeper(
		app.Encoding.Codec,
		app.Encoding.LegacyAmino,
		runtime.NewKVStoreService(app.StoreKeys[slashingtypes.StoreKey]),
		app.StakingKeeper,
		govAuthority,
	)

	app.StakingKeeper.SetHooks(
		stakingtypes.NewMultiStakingHooks(
			app.DistributionKeeper.Hooks(),
			app.SlashingKeeper.Hooks(),
		),
	)

	app.FeeGrantKeeper = feegrantkeeper.NewKeeper(
		app.Encoding.Codec,
		runtime.NewKVStoreService(app.StoreKeys[feegranttypes.StoreKey]),
		app.AccountKeeper,
	)

	app.AuthzKeeper = authzkeeper.NewKeeper(
		runtime.NewKVStoreService(app.StoreKeys[authzkeeper.StoreKey]),
		app.Encoding.Codec,
		app.MsgServiceRouter(),
		app.AccountKeeper,
	)

	if skipUpgradeHeights == nil {
		skipUpgradeHeights = map[int64]bool{}
	}
	app.UpgradeKeeper = upgradekeeper.NewKeeper(
		skipUpgradeHeights,
		runtime.NewKVStoreService(app.StoreKeys[upgradetypes.StoreKey]),
		app.Encoding.Codec,
		homePath,
		app.BaseApp,
		govAuthority,
	)

	govRouter := govv1beta1.NewRouter()
	govRouter.AddRoute(govtypes.RouterKey, govv1beta1.ProposalHandler)
	govKeeper := govkeeper.NewKeeper(
		app.Encoding.Codec,
		runtime.NewKVStoreService(app.StoreKeys[govtypes.StoreKey]),
		app.AccountKeeper,
		app.BankKeeper,
		app.DistributionKeeper,
		app.MsgServiceRouter(),
		govtypes.DefaultConfig(),
		govAuthority,
		govkeeper.NewDefaultCalculateVoteResultsAndVotingPower(app.StakingKeeper),
	)
	govKeeper.SetLegacyRouter(govRouter)
	app.GovKeeper = *govKeeper.SetHooks(govtypes.NewMultiGovHooks())

	app.EvidenceKeeper = *evidencekeeper.NewKeeper(
		app.Encoding.Codec,
		runtime.NewKVStoreService(app.StoreKeys[evidencetypes.StoreKey]),
		app.StakingKeeper,
		app.SlashingKeeper,
		app.AccountKeeper.AddressCodec(),
		runtime.ProvideCometInfoService(),
	)

	return nil
}

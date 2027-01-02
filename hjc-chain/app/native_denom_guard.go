package app

import (
	"context"
	"encoding/json"
	"fmt"

	sdkmath "cosmossdk.io/math"
	"github.com/cosmos/cosmos-sdk/codec"
	sdk "github.com/cosmos/cosmos-sdk/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	mintmodule "github.com/cosmos/cosmos-sdk/x/mint"
	mintkeeper "github.com/cosmos/cosmos-sdk/x/mint/keeper"
	minttypes "github.com/cosmos/cosmos-sdk/x/mint/types"
	stakingmodule "github.com/cosmos/cosmos-sdk/x/staking"
	stakingkeeper "github.com/cosmos/cosmos-sdk/x/staking/keeper"
	stakingtypes "github.com/cosmos/cosmos-sdk/x/staking/types"
)

// HJCNoAutomaticMintFn keeps issuance disabled until HJC tokenomics and
// validator-reward policy are explicitly approved. The bank keeper's hard
// supply cap remains active independently of this policy.
func HJCNoAutomaticMintFn(_ sdk.Context, _ *mintkeeper.Keeper) error {
	return nil
}

// HJCMintAppModuleBasic supplies HJC-specific mint genesis defaults.
type HJCMintAppModuleBasic struct {
	mintmodule.AppModuleBasic
}

func (HJCMintAppModuleBasic) DefaultGenesis(cdc codec.JSONCodec) json.RawMessage {
	genesis := minttypes.DefaultGenesisState()
	genesis.Params.MintDenom = BaseDenom
	genesis.Params.MaxSupply = sdkmath.NewInt(MaxSupplyBaseUnits)
	bz, err := cdc.MarshalJSON(genesis)
	if err != nil {
		panic(fmt.Errorf("marshal HJC mint default genesis: %w", err))
	}
	return bz
}

// HJCStakingAppModule wraps the SDK module so governance cannot change HJC's
// consensus bond denomination through MsgUpdateParams.
type HJCStakingAppModule struct {
	stakingmodule.AppModule
	keeper *stakingkeeper.Keeper
}

func newHJCStakingAppModule(
	cdc codec.Codec,
	keeper *stakingkeeper.Keeper,
	accountKeeper stakingtypes.AccountKeeper,
	bankKeeper stakingtypes.BankKeeper,
) HJCStakingAppModule {
	return HJCStakingAppModule{
		AppModule: stakingmodule.NewAppModule(cdc, keeper, accountKeeper, bankKeeper),
		keeper:    keeper,
	}
}

func (m HJCStakingAppModule) RegisterServices(cfg module.Configurator) {
	stakingtypes.RegisterMsgServer(cfg.MsgServer(), hjcStakingMsgServer{
		MsgServer: stakingkeeper.NewMsgServerImpl(m.keeper),
	})
	stakingtypes.RegisterQueryServer(cfg.QueryServer(), stakingkeeper.NewQuerier(m.keeper))
}

type hjcStakingMsgServer struct {
	stakingtypes.MsgServer
}

func (s hjcStakingMsgServer) UpdateParams(
	ctx context.Context,
	req *stakingtypes.MsgUpdateParams,
) (*stakingtypes.MsgUpdateParamsResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("HJC staking parameter update is required")
	}
	if req.Params.BondDenom != BaseDenom {
		return nil, fmt.Errorf("HJC staking bond denomination is fixed at %q", BaseDenom)
	}
	return s.MsgServer.UpdateParams(ctx, req)
}

// HJCMintAppModule wraps the SDK module so governance cannot change HJC's mint
// denomination or raise/remove the SDK mint module's secondary supply ceiling.
type HJCMintAppModule struct {
	mintmodule.AppModule
	keeper      mintkeeper.Keeper
	initialized bool
}

func newHJCMintAppModule(
	cdc codec.Codec,
	keeper mintkeeper.Keeper,
	accountKeeper minttypes.AccountKeeper,
) HJCMintAppModule {
	return HJCMintAppModule{
		AppModule:   mintmodule.NewAppModule(cdc, keeper, accountKeeper, nil),
		keeper:      keeper,
		initialized: true,
	}
}

func (m HJCMintAppModule) RegisterServices(cfg module.Configurator) {
	minttypes.RegisterMsgServer(cfg.MsgServer(), hjcMintMsgServer{
		MsgServer: mintkeeper.NewMsgServerImpl(m.keeper),
	})
	minttypes.RegisterQueryServer(cfg.QueryServer(), mintkeeper.NewQueryServerImpl(m.keeper))
}

type hjcMintMsgServer struct {
	minttypes.MsgServer
}

func (s hjcMintMsgServer) UpdateParams(
	ctx context.Context,
	req *minttypes.MsgUpdateParams,
) (*minttypes.MsgUpdateParamsResponse, error) {
	if req == nil {
		return nil, fmt.Errorf("HJC mint parameter update is required")
	}
	if req.Params.MintDenom != BaseDenom {
		return nil, fmt.Errorf("HJC mint denomination is fixed at %q", BaseDenom)
	}
	maximum := sdkmath.NewInt(MaxSupplyBaseUnits)
	if req.Params.MaxSupply.IsNil() || !req.Params.MaxSupply.Equal(maximum) {
		return nil, fmt.Errorf("HJC mint maximum supply is fixed at %s uhjc", maximum)
	}
	return s.MsgServer.UpdateParams(ctx, req)
}

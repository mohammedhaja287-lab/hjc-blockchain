package hjcd

import (
	"errors"
	"os"

	cmtcfg "github.com/cometbft/cometbft/config"
	dbm "github.com/cosmos/cosmos-db"
	"cosmossdk.io/client/v2/helpers"
	"cosmossdk.io/log/v2"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/config"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/server"
	serverconfig "github.com/cosmos/cosmos-sdk/server/config"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
	"github.com/cosmos/cosmos-sdk/types/module"
	authtypes "github.com/cosmos/cosmos-sdk/x/auth/types"
	genutilcli "github.com/cosmos/cosmos-sdk/x/genutil/client/cli"
	"github.com/spf13/cast"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	hjcapp "github.com/mohammedhaja287-lab/hjc-chain/app"
)

var DefaultNodeHome string

func init() {
	home, err := helpers.GetNodeHomeDirectory(".hjc")
	if err != nil {
		panic(err)
	}
	DefaultNodeHome = home
}

// NewRootCmd creates the HJC daemon command tree and initializes the SDK
// address configuration before any codec or keeper is constructed.
func NewRootCmd() *cobra.Command {
	hjcapp.ConfigureSDKAddressPrefixes()

	tempOpts := viper.New()
	tempOpts.Set(flags.FlagHome, DefaultNodeHome)
	tempApp, err := hjcapp.NewHJCApp(log.NewNopLogger(), dbm.NewMemDB(), tempOpts, DefaultNodeHome, nil)
	if err != nil {
		panic(err)
	}
	encoding := tempApp.Encoding

	clientCtx := client.Context{}.
		WithCodec(encoding.Codec).
		WithInterfaceRegistry(encoding.InterfaceRegistry).
		WithTxConfig(encoding.TxConfig).
		WithLegacyAmino(encoding.LegacyAmino).
		WithInput(os.Stdin).
		WithAccountRetriever(authtypes.AccountRetriever{}).
		WithHomeDir(DefaultNodeHome).
		WithViper("hjcd")

	rootCmd := &cobra.Command{
		Use:           "hjcd",
		Short:         "HJC blockchain daemon",
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SetOut(cmd.OutOrStdout())
			cmd.SetErr(cmd.ErrOrStderr())
			clientCtx = clientCtx.WithCmdContext(cmd.Context())
			var err error
			clientCtx, err = client.ReadPersistentCommandFlags(clientCtx, cmd.Flags())
			if err != nil {
				return err
			}
			clientCtx, err = config.ReadFromClientConfig(clientCtx)
			if err != nil {
				return err
			}
			if err := client.SetCmdClientContextHandler(clientCtx, cmd); err != nil {
				return err
			}
			return server.InterceptConfigsPreRunHandler(cmd, "", nil, cmtcfg.DefaultConfig())
		},
	}

	rootCmd.AddCommand(genutilcli.InitCmd(tempApp.BasicModuleManager, DefaultNodeHome))
	rootCmd.AddCommand(server.StatusCommand())
	server.AddCommandsWithStartCmdOptions(
		rootCmd,
		DefaultNodeHome,
		newApp,
		exportApp,
		server.StartCmdOptions{},
	)
	return rootCmd
}

func newApp(logger log.Logger, db dbm.DB, appOpts servertypes.AppOptions) servertypes.Application {
	home := cast.ToString(appOpts.Get(flags.FlagHome))
	if home == "" {
		home = DefaultNodeHome
	}
	skipUpgradeHeights := make(map[int64]bool)
	for _, height := range cast.ToIntSlice(appOpts.Get(server.FlagUnsafeSkipUpgrades)) {
		skipUpgradeHeights[int64(height)] = true
	}
	baseAppOptions := server.DefaultBaseappOptions(appOpts)
	hjc, err := hjcapp.NewHJCApp(logger, db, appOpts, home, skipUpgradeHeights, baseAppOptions...)
	if err != nil {
		panic(err)
	}
	if err := hjc.LoadLatestVersion(); err != nil {
		panic(err)
	}
	return hjc
}

func exportApp(
	logger log.Logger,
	db dbm.DB,
	height int64,
	forZeroHeight bool,
	jailAllowedAddrs []string,
	appOpts servertypes.AppOptions,
	modulesToExport []string,
) (servertypes.ExportedApp, error) {
	if forZeroHeight {
		return servertypes.ExportedApp{}, errors.New("HJC zero-height export is not supported yet")
	}
	home := cast.ToString(appOpts.Get(flags.FlagHome))
	if home == "" {
		home = DefaultNodeHome
	}
	skipUpgradeHeights := make(map[int64]bool)
	for _, h := range cast.ToIntSlice(appOpts.Get(server.FlagUnsafeSkipUpgrades)) {
		skipUpgradeHeights[int64(h)] = true
	}
	hjc, err := hjcapp.NewHJCApp(logger, db, appOpts, home, skipUpgradeHeights, server.DefaultBaseappOptions(appOpts)...)
	if err != nil {
		return servertypes.ExportedApp{}, err
	}
	if height >= 0 {
		if err := hjc.LoadHeight(height); err != nil {
			return servertypes.ExportedApp{}, err
		}
	} else if err := hjc.LoadLatestVersion(); err != nil {
		return servertypes.ExportedApp{}, err
	}
	return hjc.ExportAppStateAndValidators(false, jailAllowedAddrs, modulesToExport)
}

// Compile-time guard for the module basic manager used by the init command.
var _ module.BasicManager = (module.BasicManager)(nil)

package hjcd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"cosmossdk.io/client/v2/helpers"
	"cosmossdk.io/log/v2"
	cmtcfg "github.com/cometbft/cometbft/config"
	dbm "github.com/cosmos/cosmos-db"
	"github.com/cosmos/cosmos-sdk/client"
	"github.com/cosmos/cosmos-sdk/client/config"
	"github.com/cosmos/cosmos-sdk/client/flags"
	"github.com/cosmos/cosmos-sdk/client/keys"
	"github.com/cosmos/cosmos-sdk/server"
	servertypes "github.com/cosmos/cosmos-sdk/server/types"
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

	initCmd := genutilcli.InitCmd(tempApp.BasicModuleManager, DefaultNodeHome)
	defaultDenomFlag := initCmd.Flags().Lookup(genutilcli.FlagDefaultBondDenom)
	if defaultDenomFlag == nil {
		panic("HJC init command is missing the default denomination flag")
	}
	defaultDenomFlag.DefValue = hjcapp.BaseDenom
	if err := defaultDenomFlag.Value.Set(hjcapp.BaseDenom); err != nil {
		panic(fmt.Errorf("set HJC default genesis denomination: %w", err))
	}

	rootCmd.AddCommand(
		initCmd,
		genutilcli.Commands(encoding.TxConfig, tempApp.BasicModuleManager, DefaultNodeHome),
		keys.Commands(),
		server.StatusCommand(),
	)
	if err := tempApp.AutoCliOpts(clientCtx).EnhanceRootCommand(rootCmd); err != nil {
		panic(fmt.Errorf("register HJC AutoCLI commands: %w", err))
	}
	server.AddCommandsWithStartCmdOptions(
		rootCmd,
		DefaultNodeHome,
		newApp,
		exportApp,
		server.StartCmdOptions{
			DBOpener: func(rootDir string, backendType dbm.BackendType) (dbm.DB, error) {
				dataDir := filepath.Join(rootDir, "data")
				return dbm.NewDB("application", backendType, dataDir)
			},
		},
	)
	return rootCmd
}

// databaseHasEntries distinguishes a genuinely fresh database from an
// existing database whose application store cannot be loaded. Never initialize
// over a non-empty database: doing so could overwrite recoverable chain state.
func databaseHasEntries(db dbm.DB) (bool, error) {
	iterator, err := db.Iterator(nil, nil)
	if err != nil {
		return false, fmt.Errorf("inspect HJC application database: %w", err)
	}
	hasEntries := iterator.Valid()
	if err := iterator.Close(); err != nil {
		return false, fmt.Errorf("close HJC application database iterator: %w", err)
	}
	return hasEntries, nil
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
		hasEntries, inspectErr := databaseHasEntries(db)
		if inspectErr != nil {
			panic(inspectErr)
		}
		if hasEntries {
			panic(fmt.Errorf("load existing HJC application state; refusing fresh initialization because the database is non-empty: %w", err))
		}
		if initErr := hjc.Init(); initErr != nil {
			panic(fmt.Errorf("initialize fresh HJC application state after empty database check: %w", initErr))
		}
		logger.Info("Initialized fresh HJC application store", "height", hjc.LastBlockHeight(), "app_hash", fmt.Sprintf("%X", hjc.LastCommitID().Hash))
		return hjc
	}
	logger.Info("Loaded existing HJC application store", "height", hjc.LastBlockHeight(), "app_hash", fmt.Sprintf("%X", hjc.LastCommitID().Hash))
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
		if err := hjc.LoadVersion(height); err != nil {
			return servertypes.ExportedApp{}, err
		}
	} else if err := hjc.LoadLatestVersion(); err != nil {
		return servertypes.ExportedApp{}, err
	}
	return hjc.ExportAppStateAndValidators(false, jailAllowedAddrs, modulesToExport)
}

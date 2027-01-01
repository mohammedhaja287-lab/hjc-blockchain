package hjcd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

	rootCmd.AddCommand(
		genutilcli.InitCmd(tempApp.BasicModuleManager, DefaultNodeHome),
		genutilcli.Commands(encoding.TxConfig, tempApp.BasicModuleManager, DefaultNodeHome),
		keys.Commands(),
		server.StatusCommand(),
	)
	server.AddCommandsWithStartCmdOptions(
		rootCmd,
		DefaultNodeHome,
		newApp,
		exportApp,
		server.StartCmdOptions{
			DBOpener: func(rootDir string, backendType dbm.BackendType) (dbm.DB, error) {
				dataDir := filepath.Join(rootDir, "data")
				db, err := dbm.NewDB("application", backendType, dataDir)
				if err != nil {
					return nil, err
				}
				fmt.Fprintf(os.Stderr, "HJC_DB_OPEN root=%q data=%q backend=%q\\n", rootDir, dataDir, backendType)
				iterator, err := db.Iterator(nil, nil)
				if err != nil {
					_ = db.Close()
					return nil, fmt.Errorf("inspect HJC application database keys: %w", err)
				}
				for ; iterator.Valid(); iterator.Next() {
					fmt.Fprintf(os.Stderr, "HJC_DB_KEY key=%q value=%X\\n", iterator.Key(), iterator.Value())
				}
				if err := iterator.Close(); err != nil {
					_ = db.Close()
					return nil, fmt.Errorf("close HJC application database key iterator: %w", err)
				}
				return db, nil
			},
		},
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
	// Existing nodes must load their committed state. A brand-new node has
	// no store version yet, so initialize the mounted stores without loading.
	if err := hjc.LoadLatestVersion(); err != nil {
		logger.Info("HJC application store load failed", "error", err, "home", home)
		if !strings.Contains(err.Error(), "version does not exist") {
			panic(fmt.Errorf("load HJC application state: %w", err))
		}
		iterator, iterErr := db.Iterator(nil, nil)
		if iterErr != nil {
			panic(fmt.Errorf("inspect HJC application database after load failure: %w", iterErr))
		}
		databaseHasData := iterator.Valid()
		closeErr := iterator.Close()
		if closeErr != nil {
			panic(fmt.Errorf("close HJC application database iterator: %w", closeErr))
		}
		if databaseHasData {
			panic(fmt.Errorf("refusing to initialize over non-empty HJC application database: %w", err))
		}
		if initErr := hjc.Init(); initErr != nil {
			panic(fmt.Errorf("initialize fresh HJC application state: %w", initErr))
		}
		logger.Info("Initialized fresh HJC application store", "height", hjc.LastBlockHeight(), "app_hash", fmt.Sprintf("%X", hjc.LastCommitID().Hash))
	} else {
		logger.Info("Loaded existing HJC application store", "height", hjc.LastBlockHeight(), "app_hash", fmt.Sprintf("%X", hjc.LastCommitID().Hash))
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
		if err := hjc.LoadVersion(height); err != nil {
			return servertypes.ExportedApp{}, err
		}
	} else if err := hjc.LoadLatestVersion(); err != nil {
		return servertypes.ExportedApp{}, err
	}
	return hjc.ExportAppStateAndValidators(false, jailAllowedAddrs, modulesToExport)
}

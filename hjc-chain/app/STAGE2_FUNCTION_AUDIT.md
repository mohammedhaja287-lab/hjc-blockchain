# HJC Stage 2 Function and Architecture Audit

Audit target: `migration/cosmos-sdk-cometbft`
Audited commit: `8729d8631993400b88dba30075435c09648ba7fe`
Framework pins: Cosmos SDK v0.55.2, CometBFT v0.40.1, Go 1.27.3.

## Executive result

Stage 2 is **not complete**. The branch has a compiling BaseApp/core-keeper foundation and useful configuration/genesis/mint helper functions. It does not yet contain a launchable Cosmos SDK application, module manager, active genesis lifecycle, or `hjcd` daemon.

The existing HJC prototype under the module root is separate and must remain preserved. Its `main.go`, signed-transaction and wallet functions are not the Cosmos SDK application entry point.

## Existing application function inventory

| File | Functions / declarations | Current role and limitation |
|---|---|---|
| `app/base_app.go` | `NewHJCBaseApp`, `newHJCBaseAppWithEncoding` | Creates BaseApp, encoding, store keys, block execution configuration and streaming services. It does not install an HJC InitChainer, module manager, ante/post handlers or daemon. Confirm the exact store-mounting semantics of v0.55.2 `blockexec.Apply` in the integration constructor. |
| `app/app_foundation.go` | `HJCApp`, `NewHJCAppFoundation` | Combines BaseApp, encoding, store keys, account/bank keepers and consensus-parameter keeper. The type is explicitly documented as partial and is not yet a complete server application. |
| `app/core_keepers.go` | `HJCCoreKeepers`, `NewHJCCoreKeepers` | Constructs auth/account and bank keepers, applies module-account permissions/blocked addresses and wraps the bank keeper with the mint restriction. Does not construct staking, mint, distribution, slashing, governance, upgrade, evidence, feegrant or authz keepers. |
| `app/encoding.go` | `EncodingConfig`, `MakeEncodingConfig` | Creates interface registry, proto codec, LegacyAmino and transaction config. Depends on SDK address configuration being done first. |
| `app/sdk_config.go` | `ConfigureSDKAddressPrefixes` | Sets approved `cosmos` account, validator and consensus prefixes, then seals global SDK config. Must be called once before codecs/keepers/BaseApp. The final app constructor/daemon must guarantee this ordering. |
| `app/store_keys.go` | `NewHJCStoreKeys` | Creates 12 persistent store keys: auth, bank, staking, mint, distribution, slashing, governance, consensus, upgrade, feegrant, evidence and authz. |
| `app/store_key_list.go` | `HJCStoreKeyList` | Validates required keys and returns deterministic mount order. Store-key existence alone does not wire modules or keepers. |
| `app/module_account_permissions.go` | `HJCModuleAccountPermissions` | Defines fee collector, distribution, mint, bonded/not-bonded staking pools and governance permissions. Compare against the pinned SDK SimApp permissions: its v0.55.x reference also declares the staking key-rotation fee pool; decide whether HJC enables that feature and include its account/permission if required. |
| `app/blocked_module_addresses.go` | `HJCBlockedModuleAddresses` | Blocks ordinary bank sends to module accounts except governance deposits. Must remain synchronized with the final module-account permission map. |
| `app/mint_restriction.go` | `HJCMintingRestriction` | Rejects invalid mint coins and HJC mints that would put current bank supply above 21,000,000 HJC. It only protects calls routed through the restricted bank keeper's MintCoins path. |
| `app/bank_keeper_restriction.go` | `EnforceHJCSupplyCap` | Installs the mint restriction on a bank keeper. Every keeper that can mint must receive/use this same restricted bank keeper. |
| `app/genesis_supply.go` | `ValidateGenesisSupply` | Validates a supplied integer total against the cap; currently a standalone helper. |
| `app/bank_genesis_supply.go` | `ValidateBankGenesisSupply` | Calls bank genesis validation, sums all genesis account balances in `uhjc`, and rejects a total above the cap. |
| `app/app_genesis_validation.go` | `ValidateAppGenesisState` | Decodes bank genesis and calls the bank supply validator. Its own comment confirms it is not active until the real InitChainer calls it before ModuleManager.InitGenesis. |
| `app/chain_config.go` | constants | Sets HJC, development chain ID `hjc-local-1`, approved `cosmos` prefix, `uhjc`, 6 decimal places and the 21-million HJC cap. The cap constant is not enforcement by itself. |
| `app/denom_metadata.go` | `HJCDenomMetadata` | Defines base/display denomination metadata. Must be installed into bank genesis/app state. |

## Existing prototype function inventory

The legacy prototype remains in `hjc-chain/main.go` and includes `calculateHash`, `createBlock`, `validateBlock`, `generateTransactionID`, `saveState`, `loadState`, `processTransaction`, `processSignedTransaction` and `main`, plus transaction/block/state types.

The separate signed transaction file defines `transactionPayload`, `SignTransaction` and `VerifySignedTransaction`. The wallet file defines `GenerateWallet`, `SaveWallet`, `LoadWallet`, `VerifyWallet`, `SignMessage` and `VerifyMessageSignature`. These prototype APIs are not Cosmos SDK module keepers or CLI commands. Preserve them; do not treat their existence as proof that `hjcd` can run.

## Existing tests and CI

The app package has focused tests for genesis helper validation, bank genesis consistency/cap, module-account blocking/permissions, chain parameters, keeper input validation, denomination metadata, mint-restriction helper behavior, SDK prefix configuration and store-key lists. These are useful unit tests, but they do not construct a complete HJC app, execute InitChain, exercise SDK module messages, launch a daemon, or test restart/recovery.

The current workflow runs gofmt, `go mod tidy`, `go test -count=1 ./...`, `go vet ./...` and `go build ./...`. All steps passed on the audited commit in Actions run #50. That proves the current scaffold compiles and its existing tests pass; it does not prove missing app/daemon behavior.

## Required implementation architecture

1. Build one complete application constructor with a single shared encoding config and store-key map. Ensure the SDK prefix config is initialized exactly once before any codec or keeper is created.
2. Construct keepers in dependency order using the restricted bank keeper: auth/account, bank, staking, mint, distribution, slashing, feegrant, authz, upgrade, evidence, governance and consensus. Install staking hooks only after distribution/slashing keepers exist. Confirm all exact constructor signatures against Cosmos SDK v0.55.2.
3. Create the module manager and basic manager. Register the selected SDK modules (including genesis utility and vesting where required), define and test pre-block, begin-block, end-block, InitGenesis and export ordering, and register message/query services through a configurator.
4. Install active BaseApp lifecycle handlers: InitChainer, pre-blocker, begin-blocker, end-blocker, ante handler and post handler. InitChainer must decode app state, call `ValidateAppGenesisState` before any module InitGenesis, set the upgrade module version map, and then initialize modules.
5. Install HJC denom metadata in genesis/default app state. Confirm that all mint-capable modules share the restricted bank keeper; audit custom supply changes and add a consensus invariant/test for the global cap. Genesis checks must run against the actual bank genesis state.
6. Add the `cmd/hjcd` daemon and root command using the pinned SDK v0.55.x server APIs, with node-home defaults, app creator, init/genesis commands and `start`.
7. Add integration tests that instantiate the real app with an in-memory DB, reject over-cap genesis before module initialization, accept valid genesis, exercise minting at/over the cap, execute representative module transactions, and verify restart/load-latest behavior.
8. Require CI to build the actual `hjcd` command and run all unit/integration tests, vet and formatting checks on the final commit.

## Key design safeguards

- Keep `1 HJC = 1,000,000 uhjc`, max supply 21,000,000 HJC and account prefix `cosmos`.
- `hjc-local-1` remains development-only; do not silently choose a production chain ID.
- Bank transfers/burns do not increase aggregate supply; the critical runtime creation path is minting. Ensure no module can bypass the restricted bank keeper.
- The bank genesis validator must be invoked by the real InitChainer, not merely tested in isolation.
- Do not mark Stage 2 complete until the application, daemon, lifecycle, supply-cap integration and current-head CI are all demonstrated by executable tests.

## Reference implementation

Use the Cosmos SDK `release/v0.55.x` SimApp constructor and matching `simapp/simd/main.go` as the API/version reference. Do not copy newer AppBuilder/depinject examples into this pinned classic application.

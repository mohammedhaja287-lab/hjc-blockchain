# HJC Stage 3 — Native Coin Implementation Audit

Status: **IN PROGRESS — configured SDK supply paths and standard reward/transfer invariants are covered by implementation tests and passing CI. Broader custom-module, upgrade-handler, and production-readiness review remains open.**
Branch: `stage-3-hjc-native-coin`
Latest verified code CI: commit `58e0ded7e72f0c5994506fdc11d1d87001cbf8c6`, push run #299, passed all 9 workflow steps.
- Push: https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53217290579
- This is push-CI evidence; it does not claim a separate PR workflow run for this commit.
Roadmap objective: implement HJC as the chain's native coin.

## 1. Fixed, approved parameters

- Chain name: HJC.
- Base denomination: `uhjc`.
- Display denomination: `HJC`.
- Precision: 6 decimal places (1 HJC = 1,000,000 uhjc).
- Maximum supply: 21,000,000 HJC = 21,000,000,000,000 uhjc.
- Account, validator, and consensus Bech32 prefix: `cosmos` (approved; do not change).
- `hjc-local-1` is development-only, not a production chain ID.

## 2. Application wiring and configured module inventory

- `NewHJCCoreKeepers` wraps the bank keeper with `EnforceHJCSupplyCap`; `NewHJCAppFoundation` stores that restricted keeper.
- `InitializeHJCModuleKeepers` passes the shared restricted bank keeper to staking, mint, distribution, and governance keepers. `InitializeHJCModules` passes it to bank, vesting, feegrant, governance, slashing, distribution, staking, and authz modules wherever their constructors accept a bank keeper.
- The default `InitializeHJCModules` constructor registers these 14 SDK modules: genutil, auth, vesting, bank, feegrant, governance, mint, slashing, distribution, staking, upgrade, evidence, authz, and consensus. The canonical module manager requires the corresponding standard modules and sets their lifecycle order.
- `HJCModuleAccountPermissions` grants the `Minter` permission only to the SDK mint module account. Staking pool accounts have staking/burn permissions; distribution and fee collector accounts have no mint permission. This is evidence about the configured module-account permissions, not a restriction on arbitrary trusted application code.
- `ValidateAppGenesisState` validates bank genesis and rejects aggregate `uhjc` balances above the maximum; it also requires staking bond denom and mint denom to be `uhjc`. The guarded InitChainer performs these checks before module genesis initialization and ensures canonical denomination metadata.
- The bank keeper's `MintCoins` path is guarded by the current-supply check. Minting up to exactly 21,000,000,000,000 `uhjc` succeeds; a further 1 `uhjc` is rejected without changing supply.
- Tests: `TestRestrictedBankKeeperEnforcesHJCSupplyCap`, `TestHJCMintingRestriction`, `TestHJCInitChainerRejectsOverSupplyBeforeModuleInitialization`, and `TestNewHJCCoreKeepersEnforcesHJCSupplyCap`.
- `TestHJCMintModuleBeginBlockRespectsSupplyCap` invokes the actual SDK mint module BeginBlocker with a controlled test MintFn and the HJC restricted bank keeper. It proves the configured keeper restriction blocks the next unit at the cap. The test MintFn is not a production inflation or reward policy.

## 3. Supply-path audit findings and runtime evidence

| Path | Finding / evidence | Status |
|---|---|---|
| Genesis balances | Aggregate bank genesis `uhjc` is validated before module initialization. | Tested |
| SDK mint BeginBlocker | Actual SDK BeginBlocker uses the restricted HJC bank keeper; exact-cap and over-cap behavior tested. | Tested |
| Bank transfers and transaction fees | CI #235 exercised a live transfer and a 1 `uhjc` fee. These move existing coins. | Tested in local daemon |
| Staking delegation / unbonding | SDK staking keeper uses the shared bank keeper; delegation/unbonding move existing funds. `TestHJCUnbondingPreservesSupply` checks total supply after unbonding. | Tested |
| Validator commission withdrawal | Actual SDK distribution keeper moves commission from distribution module account; `TestHJCValidatorCommissionWithdrawalPreservesSupply` checks total supply unchanged. | Tested |
| Delegator reward withdrawal | Actual SDK distribution keeper moves rewards from distribution module account; `TestHJCDelegatorRewardWithdrawalPreservesSupply` checks total supply unchanged. | Tested |
| Slashing | `TestHJCValidatorSlashingReducesSupply` invokes the actual SDK staking keeper `Slash` path with the HJC restricted bank keeper; it verifies the expected burn and exact total-supply decrease. | Runtime keeper integration test |
| Vesting, governance deposits, feegrant, authz | Configured standard modules are wired to the shared bank keeper; ordinary transfers do not create supply. | Wiring/source review |
| Custom modules and upgrade handlers | Not exhaustively audited. A custom module or upgrade handler is trusted application code and could add an alternate state/supply mutation path if implemented unsafely. | Open |

The Cosmos SDK v0.55.2 staking and distribution bank-keeper interfaces used here expose transfer/burn/query operations, not `MintCoins`. Standard distribution reward withdrawals and staking transfers therefore move existing funds. The mint module is the configured issuance module and receives the restricted bank keeper.

Runtime keeper-level tests use actual SDK keepers with the HJC restricted bank keeper. They are not a full multi-validator production-network simulation.

## 4. Upgrade and migration lifecycle review

- The application constructs the SDK v0.55.2 `UpgradeKeeper` with the governance module account as authority, registers the standard `x/upgrade` module, places it first in the PreBlock order, and routes BaseApp's PreBlock callback through `ModuleManager.PreBlock`. Genesis validation completes before `SetModuleVersionMap` and module `InitGenesis` are called.
- The current application still registers **no release-specific named upgrade handler** and configures no store-loader migrations. This is deliberate: no HJC upgrade plan/name or state migration has been approved, so registering a fabricated name or no-op handler would be unsafe.
- New code now provides `HJCApp.RegisterHJCUpgradeHandler` and the validated `RegisterHJCUpgradeHandler` helper. They reject missing keepers, empty/whitespace names, nil handlers, and duplicate registrations, and verify that the SDK keeper accepted the exact name. The caller must supply the exact approved on-chain plan name and release-specific handler.
- `NewHJCModuleMigrationHandler` wraps SDK v0.55.2 `ModuleManager.RunMigrations` using the stored `fromVM` and the application's configured module configurator. Plan-specific handlers can wrap it with reviewed application-state changes and post-migration invariants.
- SDK v0.55.2's upgrade PreBlocker requires the exact handler when the plan is due and aborts if it is missing. It also aborts if the new binary registers the handler before the plan's execution height. Therefore, the handler must be included only in the release binary intended to execute the approved plan, not prematurely in the currently running binary.
- No concrete HJC plan handler is registered yet because no plan name or migration scope has been approved. This work closes the unsafe/missing registration mechanism, not the future release's actual migration implementation. A store-loader remains required when store keys are added, renamed, or deleted.

## 5. Audit limitations and extension-point risks

- The default `NewHJCApp` path constructs the fixed standard module set above. The module-manager constructor enforces the exact allowlist of those 14 module names and checks each module's concrete Go type against the corresponding Cosmos SDK v0.55.2 `AppModule` type. This rejects a custom implementation impersonating an approved module by returning its name. The same implementation check runs again immediately before service registration. Tests cover the exact approved name set, custom-module rejection, duplicate rejection, and rejection of an impersonated `auth` module. This guards module identity, but does not independently prove the keeper values inside a genuine SDK module were constructed safely; the normal HJC constructor's keeper wiring remains the trusted assembly path. Adding a custom module still requires explicit review and tests demonstrating safe keeper wiring and supply behavior.
- Upgrade handlers and migrations remain trusted code and are not constrained by the module-name allowlist. Every future upgrade must be reviewed for direct store writes, supply changes, altered module permissions, replacement keepers, or new issuance paths.
- The cap restriction protects the bank keeper's guarded mint path. It is not a proof against arbitrary direct KV-store manipulation by application code, unsafe custom modules, malicious upgrade handlers, or an incorrectly assembled alternate application.
- SDK module source and interfaces reviewed here correspond to Cosmos SDK v0.55.2. Repeat this audit on every SDK/dependency upgrade and review the exact source version being built.
- The current evidence does not constitute an independent security audit, formal verification, production deployment test, or full adversarial validator-network test.

## 6. Remaining decisions and production work

1. No named upgrade handler or store-loader migration is registered in the current app. Do not schedule an upgrade plan until a release-specific handler and any required store loader are implemented, reviewed, and tested. Review every future migration for direct store writes, supply changes, altered module permissions, replacement keepers, and new issuance paths. The module manager rejects unreviewed extra modules.
2. No initial allocation amounts or recipient categories have been approved. Do not invent recipients or balances.
3. No long-term inflation, block reward, or issuance schedule has been approved. Do not infer one from the test MintFn or local CI issuance.
4. CI's local minimum gas price of `0uhjc` and the tested 1 `uhjc` fee are development evidence, not an approved production fee/gas policy.
5. Production chain ID remains undecided; `hjc-local-1` is development-only.
6. The latest recorded code-validation push run is #299 on commit `58e0ded7e72f0c5994506fdc11d1d87001cbf8c6`; all 9 workflow steps passed. This audit-document correction must itself pass CI before it is considered verified. Stage 3 acceptance remains open until the remaining review is completed and its evidence is recorded. PR #1 must not be merged unless the user explicitly authorizes the merge.

## 7. CI evidence

The latest code-validation push workflow run (#299) completed successfully with all 9 steps passing:
- Formatting.
- Dependency resolution and IAVL recovery.
- Validator genesis, daemon startup, and restart recovery smoke test.
- All HJC package tests.
- `go vet ./...`.
- `go build ./...`.

The passing CI runs validate the tested commit and workflow only; they do not close the broader audit limitations above.

## 8. Acceptance rule

Mark Stage 3 complete only when the native `uhjc` denomination is wired into actual genesis/runtime state, staking and fees are proven to use `uhjc`, all configured issuance/reward paths are covered by appropriate cap/invariant tests, the custom-module and upgrade extension risks are addressed for the intended Stage 3 scope, policy decisions are explicitly approved or deliberately deferred, and the complete integration suite passes. Do not merge PR #1 until acceptance checks are complete and the user explicitly authorizes the merge.

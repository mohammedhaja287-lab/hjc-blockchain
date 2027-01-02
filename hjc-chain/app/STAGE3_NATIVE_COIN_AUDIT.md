# HJC Stage 3 — Native Coin Implementation Audit

Status: **STAGE 3 COMPLETE — CODE MILESTONE VERIFIED. Production launch remains deferred on the explicit decisions in Section 7.**
Branch: `stage-3-hjc-native-coin`
Verified code commit: `29edfd44ca738de8adca4fa6262329b2d619e458`
- Push CI run #53225320250: https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53225320250 — all 9 workflow steps passed.
- PR CI run #53225322751: https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53225322751 — pending at the time of this audit update.
- PR #1 remains open, draft, and unmerged. Do not merge without explicit user approval.

Roadmap objective: implement HJC as the chain's native coin, with supply and denomination invariants enforced in the application.

## 1. Fixed, approved parameters

- Chain name: HJC.
- Base denomination: `uhjc`.
- Display denomination: `HJC`.
- Precision: 6 decimal places (1 HJC = 1,000,000 uhjc).
- Maximum supply: 21,000,000 HJC = 21,000,000,000,000 uhjc.
- Account, validator, and consensus Bech32 prefix: `cosmos` (approved; do not change).
- `hjc-local-1` is development-only, not a production chain ID.

## 2. Application construction and module protections

- `NewHJCApp` is the public atomic constructor. Partial foundation/keeper/module assembly functions are private.
- The module manager, configurator, and upgrade keeper are private HJCApp fields. The application no longer exposes a generic unguarded app-level upgrade-handler registration method.
- `NewHJCCoreKeepers` wraps the bank keeper with `EnforceHJCSupplyCap`; the same restricted keeper is used by the configured SDK modules that accept a bank keeper.
- The default application contains exactly 14 approved SDK modules: genutil, auth, vesting, bank, feegrant, governance, mint, slashing, distribution, staking, upgrade, evidence, authz, and consensus.
- The module manager validates the exact module-name allowlist and concrete implementations. The reviewed HJC mint and staking wrappers are required for those two modules; the genuine Cosmos SDK genutil wrapper is explicitly checked.
- The module manager's approved PreBlock, BeginBlock, EndBlock, InitGenesis, and ExportGenesis orders are checked. The manager is revalidated immediately before genesis, block lifecycle callbacks, migrations, and export.
- The manager and configurator are not exposed through HJCApp, preventing callers from replacing the configured module set or registering unreviewed services through those fields.
- `HJCModuleAccountPermissions` grants the `Minter` permission only to the SDK mint module account. This describes the configured module-account permissions, not a restriction on arbitrary trusted application code.

## 3. Native denomination, genesis, and issuance controls

- `HJCMintAppModuleBasic` generates mint genesis with `MintDenom=uhjc` and `MaxSupply=21,000,000,000,000`.
- The CLI smoke test verifies staking bond denom `uhjc`, mint denom `uhjc`, and the exact mint maximum in generated genesis.
- `ValidateAppGenesisState` validates bank genesis and rejects aggregate `uhjc` balances above the maximum. It requires staking bond denom and mint denom to be `uhjc`, and requires the SDK mint maximum to equal the HJC maximum.
- `HJCStakingAppModule` registers a guarded staking MsgServer that rejects `MsgUpdateParams` changes to the staking bond denomination.
- `HJCMintAppModule` registers a guarded mint MsgServer that rejects changes to the mint denomination or the SDK mint maximum.
- The bank keeper's `MintCoins` restriction enforces the live HJC supply cap and rejects minting any non-HJC denomination.
- Automatic issuance is deliberately disabled through `HJCNoAutomaticMintFn` until HJC tokenomics and validator-reward policy are explicitly approved. This is a fail-closed development policy, not a decision that HJC must permanently have zero inflation.
- The SDK mint module's maximum supply is fixed at the HJC cap as a secondary limit. The bank keeper restriction remains the independent consensus/application enforcement boundary.
- Tests cover exact-cap minting, over-cap rejection without supply change, non-HJC mint rejection, mint/staking parameter update rejection, HJC mint genesis defaults, and zero automatic issuance.
- The actual SDK mint BeginBlocker is tested with a controlled fixture MintFn to prove the restricted bank keeper rejects the next unit at the cap. That fixture is test-only and is not a production issuance policy.

## 4. Supply-path integration evidence

| Path | Finding / evidence | Status |
|---|---|---|
| Genesis balances | Aggregate bank genesis `uhjc` is validated before module initialization. Generated CLI genesis also checks denomination and mint maximum. | Tested |
| SDK mint BeginBlocker | Production HJC MintFn is a no-op pending policy approval; separate actual SDK BeginBlocker fixture tests the restricted mint path at the cap. | Tested |
| Non-HJC issuance | HJC bank keeper restriction rejects minting denominations other than `uhjc`. | Tested |
| Bank transfers and transaction fees | CI smoke test exercises a live transfer and fee; these move existing coins. | Tested in local daemon |
| Staking delegation / unbonding | Actual SDK staking keeper uses the shared restricted bank keeper; tests check total supply remains unchanged. | Tested |
| Validator commission withdrawal | Actual SDK distribution keeper moves commission from the distribution module account; total supply remains unchanged. | Tested |
| Delegator reward withdrawal | Actual SDK distribution keeper moves rewards from the distribution module account; total supply remains unchanged. | Tested |
| Slashing | Actual SDK staking keeper `Slash` path burns coins; test verifies expected burn and total-supply decrease. | Runtime keeper integration test |
| Governance deposits, feegrant, authz, vesting | Standard configured modules use the shared restricted bank keeper; reviewed for ordinary transfer/burn paths. | Wiring/source review |
| Module identity and order mutation | Post-construction module replacement and lifecycle-order mutation are rejected before execution. | Tested |
| Upgrade/migration state changes | Real SDK UpgradeKeeper execution runs HJC post-migration supply and native-denomination invariants. | Tested |

The configured standard staking and distribution keeper interfaces expose transfer/burn/query operations rather than arbitrary mint authority. The SDK mint module is the only configured module account with the `Minter` permission.

Runtime keeper-level tests use actual SDK keepers with the HJC restricted bank keeper. They are not a full multi-validator production-network simulation.

## 5. Upgrade and migration lifecycle review

- The SDK UpgradeKeeper is constructed with governance module authority, but the keeper itself is private within HJCApp.
- The standard `x/upgrade` module is registered first in the PreBlock order.
- The only HJCApp-level registration path is `RegisterGuardedHJCUpgradeHandler`. It registers a standard SDK migration handler wrapped with mandatory live invariants.
- The mandatory post-migration checks read the actual bank keeper's `uhjc` supply, the actual staking keeper's bond denomination, and the actual mint keeper's denomination and maximum-supply parameter.
- The guarded handler rejects unknown or future source module-version entries, validates the module manager, runs SDK v0.55.2 `ModuleManager.RunMigrations`, checks that the returned version map exactly matches the running module manager, and then runs all required post-migration invariants.
- Integration tests execute the registered handler through the real SDK UpgradeKeeper. They prove that exact-cap supply succeeds, over-cap supply aborts, changed staking/mint denominations or an unbounded mint maximum abort migration, and unknown source module-version entries are rejected.
- No release-specific named upgrade handler is registered in the running application because no HJC upgrade plan/name or migration scope has been approved. Do not invent a plan name or register a speculative no-op handler.
- No store-loader is configured because no actual upgrade adding, renaming, or deleting stores has been approved. A release that changes store keys must implement and test the corresponding `UpgradeStoreLoader` before scheduling that plan.
- The generic migration framework is implemented; a future release still needs its exact approved plan name, app-specific state changes, and any store-loader.

## 6. Remaining audit limitations

- Trusted application code can still introduce unsafe direct KV-store writes or custom supply mutation paths. Every future custom module and upgrade must be reviewed; the exact module allowlist blocks unreviewed module additions.
- The bank keeper cap does not constitute a proof against arbitrary direct store manipulation by trusted application code, a malicious binary, or a compromised build pipeline.
- The integration suite is not an independent security audit, formal verification, or full adversarial multi-validator network test.
- SDK module/source assumptions in this audit are for Cosmos SDK v0.55.2. Repeat the review for every SDK/dependency upgrade and verify the exact version being built.
- No release-specific upgrade plan exists, so store-loader behavior for a real store migration remains conditional and untested.

## 7. Decisions deliberately deferred

1. No initial allocation amounts or recipient categories have been approved. Do not invent recipients or balances.
2. No long-term inflation, block reward, validator reward, or issuance schedule has been approved. Automatic issuance is disabled until explicit approval.
3. CI's local minimum gas price and test transaction fees are development evidence, not an approved production fee/gas policy.
4. Production chain ID remains undecided; `hjc-local-1` is development-only.
5. No production upgrade plan name or migration scope has been approved. Do not schedule one until the release-specific handler and any required store loader are implemented, reviewed, and tested.

## 8. CI evidence

Push workflow run #53224890746 completed successfully with all 9 steps passing:
- Formatting.
- Dependency resolution and IAVL recovery.
- Validator genesis, daemon startup, and restart recovery smoke test.
- All HJC package tests.
- `go vet ./...`.
- `go build ./...`.

PR workflow run #53224895954 was still pending when this audit update was prepared. The audit-document update itself must also pass CI before it is considered verified.

## 9. Stage 3 acceptance

Stage 3 code acceptance is complete on commit `29edfd44ca738de8adca4fa6262329b2d619e458`: the native `uhjc` denomination is wired into actual genesis/runtime state; the 21,000,000 HJC cap is enforced by the restricted bank keeper; staking, mint, distribution, and slashing paths are covered by actual keeper tests; module identity/order protections are active; migration postconditions read live keeper state; automatic issuance remains disabled until policy approval; and the complete integration suite passes.

Production launch remains blocked on the explicit decisions in Section 7 and a separate independent security review.

The acceptance criteria that were used are: the native `uhjc` denomination to be wired into actual genesis/runtime state; the 21,000,000 HJC cap to be enforced by the restricted bank keeper; staking, mint, and distribution paths to be covered by actual keeper tests; module identity/order protections to be active; migration postconditions to read live keeper state; automatic issuance to remain disabled until policy approval; and the complete integration suite to pass.

Production launch remains blocked on the deferred decisions above and a separate security review. Do not merge PR #1 unless the user explicitly authorizes the merge.

# HJC Stage 3 — Native Coin Implementation Audit

Status: **IN PROGRESS — denomination, staking, transfer, constructor-wired supply-cap enforcement, and SDK mint BeginBlocker cap integration verified; broader reward-path coverage and full acceptance remain open**
Branch: `stage-3-hjc-native-coin`
Latest verified CI commit: `792b1805e9177716b2c442f7d165f343725f3bb9` (run #253)
CI: https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53210199696
Roadmap objective: implement HJC as the chain's native coin.

## 1. Fixed, approved parameters

- Chain name: HJC.
- Base denomination: `uhjc`.
- Display denomination: `HJC`.
- Precision: 6 decimal places (1 HJC = 1,000,000 uhjc).
- Maximum supply: 21,000,000 HJC = 21,000,000,000,000 uhjc.
- Account, validator, and consensus Bech32 prefix: `cosmos` (approved; do not change).
- `hjc-local-1` is development-only, not a production chain ID.

## 2. Verified implementation and evidence

- `app/chain_config.go` defines the HJC denomination, six-decimal display precision, development chain ID, and maximum supply in base units.
- `app/denom_metadata.go` defines canonical bank metadata. The InitChainer inserts it into bank genesis, and CI #235 queried the metadata from a running node and verified `uhjc` / `HJC` / exponent 6.
- `app/app_genesis_validation.go` validates the aggregate `uhjc` bank-genesis supply and requires staking bond denomination and mint denomination to be `uhjc`.
- **Supply-cap keeper wiring is present in the real application construction:** `NewHJCCoreKeepers` wraps the bank keeper with `EnforceHJCSupplyCap`; `NewHJCAppFoundation` stores that returned keeper; `InitializeHJCModuleKeepers` passes the shared keeper to staking, mint, distribution, and governance; `InitializeHJCModules` passes it to bank and the other bank-dependent modules. Do not remove or bypass this shared keeper.
- `TestRestrictedBankKeeperEnforcesHJCSupplyCap` verifies minting up to exactly 21,000,000,000,000 `uhjc` succeeds, a further 1 `uhjc` is rejected, and rejected minting does not change supply. `TestHJCMintingRestriction` also covers above-cap rejection and non-HJC denomination handling.
- `TestHJCInitChainerRejectsOverSupplyBeforeModuleInitialization` verifies over-cap bank genesis is rejected before module initialization.
- **Core-keeper constructor integration test:** `TestNewHJCCoreKeepersEnforcesHJCSupplyCap` uses the actual `NewHJCCoreKeepers` constructor, confirms a mint up to the exact maximum succeeds, confirms the next 1 `uhjc` is rejected, and confirms supply remains unchanged after rejection. This tests the core-keeper constructor path; it does not claim to exercise every path in the full running application.
- **SDK mint-module BeginBlocker integration test:** `TestHJCMintModuleBeginBlockRespectsSupplyCap` constructs the actual HJC core keepers, passes the resulting restricted bank keeper to the Cosmos SDK mint keeper, and invokes the SDK `mintmodule.BeginBlocker` entry point. A controlled test MintFn mints 1 `uhjc`: issuance up to the exact HJC maximum succeeds, the next BeginBlocker issuance is rejected, and supply remains unchanged. The fixed MintFn is a test fixture, not a production inflation or reward policy.
- **CI #249** (commit `29e07d3f486e311ca87324aab855b4a4304c7c77`) passed all 9 workflow steps: formatting, dependency resolution/IAVL recovery, validator genesis/daemon/restart smoke test, all HJC package tests (including the mint BeginBlocker integration test), `go vet`, and `go build`.
- CI #235 verified live bank transfer and a 1 `uhjc` fee, live delegation of 1,000 `uhjc`, live unbonding of 400 `uhjc`, block issuance of 20 `uhjc` in the tested interval, supply remaining at or below the cap in that run, restart recovery, and unchanged AppHash/state at the checked height.

## 3. Source-level reward and withdrawal path audit

- The Cosmos SDK v0.55.2 distribution `BankKeeper` interface exposes balance queries and account/module send operations; it does not expose `MintCoins`. Distribution reward withdrawals use the distribution module account to send integer rewards to the delegator/validator withdrawal address. Decimal remainders are retained in the community-pool accounting. This is a transfer of already-issued funds, not new issuance.
- The Cosmos SDK v0.55.2 staking `BankKeeper` interface exposes delegation, undelegation, module transfers, supply queries, and burns; it does not expose `MintCoins`. Delegation and unbonding therefore move existing uhjc between accounts/module accounts, while slashing burns can reduce supply.
- HJC's `InitializeHJCModuleKeepers` passes the same restricted `app.BankKeeper` to staking, mint, and distribution keepers. `InitializeHJCModules` constructs the distribution and staking modules from those keepers. This source audit supports the conclusion that standard distribution withdrawals and staking transfers do not have a separate mint capability.
- This is source/interface and constructor-wiring evidence, not an executed end-to-end reward-withdrawal test. Dedicated runtime tests for delegator reward withdrawal, validator commission withdrawal, and unbonding supply invariance remain required before marking those paths fully tested.
- **CI #253** (commit `792b1805e9177716b2c442f7d165f343725f3bb9`) passed all 9 workflow steps: formatting, dependency resolution/IAVL recovery, validator genesis/daemon/restart smoke test, all HJC package tests, `go vet`, and `go build`. This validates the audit-document commit and existing tests; it does not substitute for the three pending runtime tests.

## 4. Remaining verification and decisions

1. **Broader reward/distribution paths:** the mint BeginBlocker issuance entry point is now explicitly tested at the cap boundary, and source wiring confirms the distribution module receives the restricted bank keeper. Additional integration coverage is still needed for relevant distribution, validator-reward, and withdrawal paths before claiming every configured reward flow is verified. Do not invent inflation or reward parameters.
2. **Fees and gas:** a real transfer paid a 1 `uhjc` fee; CI starts the local test node with `0uhjc` minimum gas price. This is development-test configuration, not an approved production minimum gas price or fee schedule.
3. **Genesis allocation and distribution:** no deterministic initial HJC allocation has been approved. Do not invent recipients or amounts.
4. **Full acceptance:** complete remaining native-coin integration coverage, rerun the complete suite, and document the exact successful commit/run.

## 5. Decisions intentionally not invented

The current project plan fixes the 21-million maximum but does not define:
- initial allocation amounts or recipient categories;
- whether any public sale or premine exists (the project plan says public sale is not planned yet);
- long-term inflation, block rewards, or issuance schedule;
- production minimum gas prices or transaction fee schedule;
- production chain ID.

Keep development defaults clearly marked as development-only and preserve the fixed maximum supply.

## 6. Acceptance rule

Mark Stage 3 complete only when the native `uhjc` denomination is wired into actual genesis/runtime state, staking and fees are proven to use `uhjc`, all configured issuance/reward paths are covered by cap enforcement tests, the remaining policy decisions are explicitly approved or deliberately deferred from the stage scope, and the complete native-coin integration suite passes. Do not merge PR #1 until acceptance checks are complete and the user explicitly authorizes the merge.

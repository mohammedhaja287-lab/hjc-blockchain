# HJC Stage 3 — Native Coin Implementation Audit

Status: **IN PROGRESS — native denomination, staking, transfer, supply-cap enforcement, SDK mint BeginBlocker, validator commission withdrawal, delegator reward withdrawal, and unbonding supply-invariance integration tests are implemented and pass CI; final Stage 3 acceptance review remains open**
Branch: `stage-3-hjc-native-coin`
Latest verified push CI commit: `0fff07bf8077789a1b4cc70f645dde2de6b8457f` (push run #277 passed all 9 steps). Matching PR run #278 is still in progress.
CI: https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53213697057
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
- **CI #277** (commit `0fff07bf8077789a1b4cc70f645dde2de6b8457f`) passed all 9 workflow steps: formatting, dependency resolution/IAVL recovery, validator genesis/daemon/restart smoke test, all HJC package tests, `go vet`, and `go build`. Matching PR run #278 is still running; do not count it as passed until it completes.
- CI #235 verified live bank transfer and a 1 `uhjc` fee, live delegation of 1,000 `uhjc`, live unbonding of 400 `uhjc`, block issuance of 20 `uhjc` in the tested interval, supply remaining at or below the cap in that run, restart recovery, and unchanged AppHash/state at the checked height.

## 3. Source-level reward and withdrawal path audit

- The Cosmos SDK v0.55.2 distribution `BankKeeper` interface exposes balance queries and account/module send operations; it does not expose `MintCoins`. Distribution reward withdrawals use the distribution module account to send integer rewards to the delegator/validator withdrawal address. Decimal remainders are retained in the community-pool accounting. This is a transfer of already-issued funds, not new issuance.
- The Cosmos SDK v0.55.2 staking `BankKeeper` interface exposes delegation, undelegation, module transfers, supply queries, and burns; it does not expose `MintCoins`. Delegation and unbonding therefore move existing uhjc between accounts/module accounts, while slashing burns can reduce supply.
- HJC's `InitializeHJCModuleKeepers` passes the same restricted `app.BankKeeper` to staking, mint, and distribution keepers. `InitializeHJCModules` constructs the distribution and staking modules from those keepers. This source audit supports the conclusion that standard distribution withdrawals and staking transfers do not have a separate mint capability.
- Runtime integration coverage is now present: `TestHJCValidatorCommissionWithdrawalPreservesSupply` exercises the SDK distribution keeper's commission withdrawal; `TestHJCDelegatorRewardWithdrawalPreservesSupply` exercises delegator reward allocation and withdrawal; and `TestHJCUnbondingPreservesSupply` exercises the SDK staking keeper's undelegation completion. Each test checks that total `uhjc` supply is unchanged while funds move to the expected recipient.
- These are keeper-level integration tests using the actual SDK keepers and HJC restricted bank keeper, not a full multi-validator production-network simulation. They establish the tested withdrawal/transfer invariants but do not prove every possible custom module or future upgrade path.

## 4. Remaining verification and decisions

1. **Broader reward/distribution paths:** SDK mint BeginBlocker, validator commission withdrawal, delegator reward withdrawal, and staking unbonding now have integration tests. Before production, audit every enabled module and custom message/service for any alternate supply mutation path, and repeat this review for every SDK upgrade. Do not invent inflation or reward parameters.
2. **Fees and gas:** a real transfer paid a 1 `uhjc` fee; CI starts the local test node with `0uhjc` minimum gas price. This is development-test configuration, not an approved production minimum gas price or fee schedule.
3. **Genesis allocation and distribution:** no deterministic initial HJC allocation has been approved. Do not invent recipients or amounts.
4. **Full acceptance:** confirm matching PR CI #278 passes on the same commit, complete the final Stage 3 acceptance review, and document any remaining scope limitations. The current integration suite covers the configured SDK mint BeginBlocker, validator commission withdrawal, delegator reward withdrawal, and staking unbonding paths listed above; broader audit of all enabled modules/custom messages and future SDK upgrades remains a production-readiness task.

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

# HJC Stage 3 — Native Coin Implementation Audit

Status: **IN PROGRESS — core denomination, staking, transfer, and keeper-level supply-cap checks verified; full acceptance remains open**
Branch: `stage-3-hjc-native-coin`
Latest verified CI commit: `071afe2e0253259899f8f8f5de307e129f45ed8e` (run #235)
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
- CI #235 verified live bank transfer and a 1 `uhjc` fee, live delegation of 1,000 `uhjc`, live unbonding of 400 `uhjc`, block issuance of 20 `uhjc` in the tested interval, supply remaining at or below the cap in that run, restart recovery, unchanged AppHash/state at the checked height, all Go tests, `go vet`, and `go build`.

## 3. Remaining verification and decisions

1. **Application-construction supply-cap integration test:** add a test that exercises the keeper returned by the same core-keeper/application construction path, rather than only constructing a bank keeper and applying the wrapper directly in the keeper test. Existing source wiring is correct, but this additional test would make the constructor-to-runtime guarantee explicit.
2. **Mint and reward paths:** the mint module receives the restricted bank keeper and live block issuance is observed in CI. Add/retain integration coverage for any additional reward/withdrawal path before claiming all reward flows are verified. Do not invent inflation or reward parameters.
3. **Fees and gas:** a real transfer paid a 1 `uhjc` fee; CI starts the local test node with `0uhjc` minimum gas price. This is development-test configuration, not an approved production minimum gas price or fee schedule.
4. **Genesis allocation and distribution:** no deterministic initial HJC allocation has been approved. Do not invent recipients or amounts.
5. **Full acceptance:** rerun the complete native-coin integration suite after the remaining tests and document the exact successful commit/run.

## 4. Decisions intentionally not invented

The current project plan fixes the 21-million maximum but does not define:
- initial allocation amounts or recipient categories;
- whether any public sale or premine exists (the project plan says public sale is not planned yet);
- long-term inflation, block rewards, or issuance schedule;
- production minimum gas prices or transaction fee schedule;
- production chain ID.

Keep development defaults clearly marked as development-only and preserve the fixed maximum supply.

## 5. Acceptance rule

Mark Stage 3 complete only when the native `uhjc` denomination is wired into actual genesis/runtime state, staking and fees are proven to use `uhjc`, all configured issuance/reward paths are covered by cap enforcement tests, the remaining policy decisions are explicitly approved or deliberately deferred from the stage scope, and the complete native-coin integration suite passes. Do not merge PR #1 until acceptance checks are complete and the user explicitly authorizes the merge.

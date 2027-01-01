# HJC Stage 2 Function and Architecture Audit

Audit target: `migration/cosmos-sdk-cometbft`
Audit baseline: `ed33722810a760f408b62b90025b90ef31670f69`
Framework pins: Cosmos SDK v0.55.2, CometBFT v0.40.1, Go 1.27.3.

## Executive result

Stage 2 is **in progress; not complete**.

The branch now contains a complete in-process application constructor, core and selected module keepers, SDK AppModules, module manager/configurator, BaseApp lifecycle handlers, guarded InitChainer, genesis supply validation, mint restriction, and the `hjcd` command tree. The prototype remains preserved separately.

GitHub Actions run [#109](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53143788545) passed formatting, `go test -count=1 ./...`, `go vet ./...`, and `go build ./...` on commit `ed33722810a760f408b62b90025b90ef31670f69`.

These checks establish compilation and the current automated test suite only. They do **not** establish a successful real node initialization/start, complete InitChain execution against a valid app genesis, keeper-level rejection of an over-cap mint, or persistent restart recovery. Do not mark Stage 2 complete until those behaviors have executable evidence.

## Current implementation inventory

| Area | Current implementation | Verification still required |
|---|---|---|
| App foundation | `NewHJCApp` builds BaseApp, shared encoding, store keys and core keepers. | Real daemon startup and persistent DB initialization. |
| Core keepers | Auth/account and bank keepers are constructed; the bank keeper is wrapped with `EnforceHJCSupplyCap`. | Actual `MintCoins` exact-cap and over-cap behavior is covered by `TestRestrictedBankKeeperEnforcesHJCSupplyCap`; full app runtime remains to be verified. |
| Module keepers | Staking, mint, distribution, slashing, governance, upgrade, evidence, feegrant and authz keepers are initialized. Mint-capable modules receive the shared restricted bank keeper. | Verify runtime module behavior and ensure no alternate supply mutation path bypasses the bank keeper. |
| Module manager | Selected SDK AppModules, basic manager, configurator and service registration are wired. | Exercise full module genesis and representative transactions. |
| Lifecycle | InitChainer, pre-blocker, begin-blocker, end-blocker, ante handler and post handler are installed. | Execute InitChain with valid and invalid app genesis; verify invalid genesis stops before module initialization. |
| Genesis supply | Bank genesis is validated and aggregate `uhjc` balances above 21,000,000 HJC are rejected before module InitGenesis. | Prove this through the installed BaseApp InitChain path, not only helper tests. |
| Daemon | `hjcd` root command registers `init`, `start`, `export` and `status`; app creator loads latest state. | Run `hjcd init`, start the node, and verify clean shutdown/restart using a temporary home. |
| Persistence | SDK persistent store and load-latest wiring are present. | Verify state survives process restart and is recovered at the expected height. |
| CI | Workflow runs gofmt, dependency resolution, all tests, vet and build. | Keep the workflow green after each additional integration test or fix. |

## Confirmed design parameters

- `1 HJC = 1,000,000 uhjc` (six decimal places).
- Maximum supply: `21,000,000 HJC`, enforced through genesis validation and the restricted bank mint path.
- Account, validator and consensus Bech32 prefix: `cosmos`.
- `hjc-local-1` is development-only; a production chain ID must be explicitly selected before production launch.
- Preserve the legacy prototype and encrypted-wallet work; do not overwrite or discard them during migration.

## Important implementation details

- `NewHJCApp` calls `NewHJCAppFoundation`, `InitializeHJCModuleKeepers`, and `InitializeHJCModules`.
- `InitializeHJCModuleManager` configures module services and installs BaseApp lifecycle handlers, including `NewHJCInitChainer`.
- `NewHJCInitChainer` validates the application genesis before writing the module version map or invoking module `InitGenesis`.
- `NewHJCCoreKeepers` applies `EnforceHJCSupplyCap`; module keepers use the resulting shared `app.BankKeeper`.
- The current application integration test verifies construction and key keeper/manager presence. The daemon test verifies command registration only; neither is a substitute for end-to-end node execution.

## Required remaining Stage 2 evidence

1. Execute the real `hjcd init` command against a temporary node home and validate generated genesis.
2. Start the daemon against that home and confirm it reaches a running consensus node state.
3. Execute the installed InitChain path with valid genesis and verify module initialization succeeds.
4. Execute InitChain with over-cap bank genesis and verify it fails before any module InitGenesis side effect.
5. **Completed in automated tests:** call the actual restricted bank keeper `MintCoins` path; mint to the exact cap successfully, reject additional `uhjc`, and confirm rejected mint does not change supply.
6. Stop and restart the daemon using the same persistent home; verify the committed application state and height are recovered.
7. Run the full CI workflow on the final Stage 2 commit and retain the successful run link.

Until all seven items are demonstrated, Stage 2 remains open.

## Latest CI evidence (2027-01-01)

GitHub Actions run [#118](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53149934319) passed on commit `6d319e625e235f449e6cacff7e7e426919135c8c`. The completed job reports success for formatting, dependency resolution, `go test -count=1 ./...`, `go vet ./...`, and `go build ./...`. This green automated CI result does not close the runtime evidence items listed above.

GitHub Actions run [#119](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53150630374) passed on commit `e5e493910b54344ee3b0bae312c3b33a7092be94`. The completed `hjc-go` job reports success for formatting, dependency resolution, `go test -count=1 ./...`, `go vet ./...`, and `go build ./...`. This confirms the audit-document commit is green; it does not close any of the six runtime/keeper evidence items above.

GitHub Actions run [#120](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53151467959) passed on commit `c1eda726f7a6e270a117a0e3a723c479f222cce1`. The completed `hjc-go` job reports success for formatting, dependency resolution, `go test -count=1 ./...`, `go vet ./...`, and `go build ./...`. This is the latest green CI evidence; it does not close any of the six runtime/keeper evidence items above.


GitHub Actions run [#125](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53152878066) passed on commit `8b00b8bb50b6a7830397bfc5003a9c54b2a4605a`. Formatting, dependency resolution, `go test -count=1 ./...`, `go vet ./...`, and `go build ./...` all completed successfully. This run includes `TestRestrictedBankKeeperEnforcesHJCSupplyCap`, which exercises the actual restricted bank keeper mint path at the exact supply cap and verifies an additional mint is rejected without changing supply. The daemon/InitChain/restart runtime evidence remains outstanding.


GitHub Actions run [#127](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53154008380) passed the real `hjcd init` command and generated-genesis checks. Run [#128](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53154856228) then attempted real daemon startup but failed at InitChain: the default `hjcd init` genesis has an empty staking validator list, so it is not a valid single-validator chain genesis. This failure is retained as an open runtime issue; it is not counted as a successful daemon test. The daemon smoke step has been removed from the fast CI lane until the test provisions a valid validator genesis. The next implementation task is to add a deterministic validator-genesis setup and then restore daemon, InitChain and restart/recovery checks.


## Final Stage 2 end-to-end review and baseline status (2027-01-01)

This section supersedes the earlier "Required remaining Stage 2 evidence" and the historical note that validator-genesis/daemon/restart verification was still outstanding. Those statements describe earlier commits and are no longer current.

GitHub Actions run [#180](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53185223393) passed on commit `6b455be626b55e0087f9e92d58ecb75b763beab9` on `migration/cosmos-sdk-cometbft`. The job completed successfully for formatting, dependency resolution and IAVL recovery, real validator-genesis setup, daemon startup, transaction submission, restart/state recovery, all HJC package tests, vet, and build.

### End-to-end transaction and monetary-policy evidence

- The workflow provisions a temporary single-validator genesis using `hjcd init`, validator and recipient keys, funded genesis accounts, `gentx`, and `collect-gentxs`; it verifies the chain ID and a non-empty validator transaction set.
- A real `hjcd tx bank send` of 1,234 uhjc is accepted and committed. The recipient balance increases by exactly 1,234 uhjc; the sender decreases by exactly 1,235 uhjc, including the 1 uhjc fee.
- The supply query is parsed strictly for the `uhjc` denomination. The observed supply increase is exactly 20 uhjc from the current block issuance (1,001,000,040 to 1,001,000,060 uhjc); the test also asserts the resulting supply is no greater than 21,000,000,000,000 uhjc.
- `TestRestrictedBankKeeperEnforcesHJCSupplyCap` exercises the actual restricted bank keeper mint path: minting to the exact maximum succeeds, an additional uhjc mint is rejected, and rejected minting leaves supply unchanged.
- `TestHJCInitChainerRejectsOverSupplyBeforeModuleInitialization` verifies over-cap genesis is rejected before the module version map is written or module InitGenesis runs.
- The daemon is stopped and restarted with the same temporary home. At the same committed height, sender/recipient balances, total supply, validator set, and AppHash are unchanged; the restarted daemon continues producing blocks.
- IAVL recovery tests, `go test -count=1 ./...`, `go vet ./...`, and `go build ./...` all pass.

### Final acceptance checklist

| Requirement | Result |
|---|---|
| Real validator genesis and `hjcd init` | PASS |
| Daemon startup and first committed blocks | PASS |
| Real committed bank transfer and fee accounting | PASS |
| Strict uhjc supply query and expected issuance | PASS |
| Exact-cap mint succeeds; over-cap mint rejected without supply mutation | PASS |
| Over-cap genesis rejected before module initialization | PASS |
| Persistent restart, same-height snapshot, and AppHash recovery | PASS |
| IAVL recovery, full tests, vet, build, formatting | PASS |

**Stage 2 implementation baseline: verified.** Run #180 is the retained green end-to-end evidence. The supply smoke test currently expects 20 uhjc of block issuance for this development-chain configuration; update that assertion if issuance parameters or block reward behavior are deliberately changed. This baseline is not a production-launch or independent security-audit approval. The production chain ID, validator operations, peer/network security, and independent security review remain separate pre-launch work.

# Stage 4 private testnet verification runbook

Status: **COMPLETE — private testnet implementation and automated acceptance evidence passed**  
Base commit: `c23e4d08fad8ba83dac84f1a80cd730581aed5bd`  
Working branch: `stage4/four-validator-snapshot-verification`

## Verified baseline

GitHub Actions run [#483](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53262547234) passed on the base commit. Its smoke test initializes one node, starts one daemon, exercises a bank transfer, staking and undelegation, stops and restarts that daemon, compares historical query state, checks the historical AppHash, and confirms block production resumes.

This is single-node restart recovery. It is **not** evidence of four-validator consensus or independent snapshot restoration.

## Implementation findings

- The current workflow's smoke test creates one temporary node home and starts one `hjcd` process.
- The daemon's `exportApp` callback supports application-state export at a selected height, but explicitly rejects zero-height export.
- The daemon's `newApp` passes `server.DefaultBaseappOptions(appOpts)` into `NewHJCApp`. In Cosmos SDK v0.55.2 this helper creates the per-home snapshot store and applies `baseapp.SetSnapshot`; the BaseApp then implements the ABCI list/offer/load/apply snapshot methods through its snapshot manager.
- The daemon exposes `--state-sync.snapshot-interval` (default `0`, which disables periodic snapshots) and `--state-sync.snapshot-keep-recent`. The existing workflow does not set a nonzero snapshot interval or verify snapshot creation, peer state sync, and restoration into a clean fifth home.
- Application export is not, by itself, proof that a CometBFT snapshot was created and restored into a separate node.
- The existing workflow does not configure four validator homes, peer identities, persistent ports, or compare block IDs/AppHashes across validators.

## Stage 4 CI evidence

GitHub Actions [run #509](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53290785955) completed successfully on this branch (head `977cb7d7e4449e061697d5c1ed5a15967ad7e920`). The workflow ran the four-validator harness, uploaded both evidence artifacts, and passed the full Go test, vet, and build steps.

The harness asserted four independent validator homes and unique keys; a common genesis with four gentxs; distinct RPC/P2P ports and explicit peers; common chain ID, block height, block IDs and AppHashes; a committed transfer queried successfully on all four nodes; and state-sync recovery into a clean fifth home from peer snapshots. At a common height, the restored node matched source block IDs, AppHashes, recipient balances, total supply, validator state, 600 uhjc delegation, and 400 uhjc unbonding state.

Run #509 uploaded `hjc-four-validator-evidence` and `hjc-smoke-test-evidence` (14-day retention). The existing single-validator smoke test also checks HJC denomination metadata and six-decimal display precision, transfer accounting, supply invariance, staking/undelegation, and restart recovery. The four-validator genesis asserts the 21,000,000,000,000 uhjc maximum supply.

## Acceptance review update from run #511

The run #511 four-validator artifact was downloaded and inspected (60 files). It contains all four source-node logs, the fifth-node state-sync log, machine-readable block/AppHash and state-query results, the genesis hash, state-sync configuration, and the result summary.

The retained logs explicitly show source snapshot creation and completion (heights 5, 10, and 15), followed on the fifth node by peer snapshot discovery, offer to the ABCI app, chunk application, AppHash verification, and successful snapshot restoration at height 15. This closes the snapshot-lifecycle evidence review for run #511.

The logs also show the ABCI application connected through CometBFT's in-process `localClient` on all five nodes. There is no separate TCP ABCI listener to allocate per node; distinct RPC and P2P listeners are the externally exposed test endpoints. The updated harness now asserts the localClient evidence, checks the expected RPC/P2P listeners, and rejects an unexpected standalone listener on port 26658.

The updated harness also adds a direct denomination-metadata query against the restored fifth node and asserts `uhjc` base denomination, `HJC` display denomination, and exponent 6. It compares that metadata with the source node.

**Pending:** the new automated listener and fifth-node denomination assertions require a fresh CI run after this update. The run #511 artifact is sufficient to reproduce its earlier assertions, but it predates those new checks; the next artifact must include the added metadata and listener evidence before the review is closed.

## Required verification

1. Create four independent node homes with unique consensus and validator keys, one shared chain ID, and a common validated genesis containing four gentxs.
2. Configure distinct P2P, RPC, and ABCI ports and explicit peer connectivity; do not reuse validator private keys.
3. Start all four daemons and wait until each reports the same chain ID and a common committed height.
4. Submit a transfer and verify its committed transaction result and resulting account balances through each node's RPC.
5. At the same committed height, compare block IDs and AppHashes reported by all four nodes.
6. Identify and exercise the supported CometBFT/SDK snapshot creation and restore mechanism. Restore into a clean fifth node home, not the source home or a copied live database.
7. Start the restored node, verify it loads the restored state and catches up, then compare its app state and AppHash with the source network at a common height.
8. Check `uhjc` precision (6 decimals), the 21,000,000 HJC cap (21,000,000,000,000 `uhjc`), balances, staking and unbonding state after recovery.
9. Upload logs and machine-readable comparison results as CI artifacts.


## Formal Stage 4 acceptance record (2027-01-02)

Stage 4 is accepted as complete for the defined private-testnet implementation and automated verification scope.

Direct branch verification:
- Branch: `stage4/four-validator-snapshot-verification`
- Verified head: `0a3fa883b1f9220b4bfd8dfb3f924e7d3943dd17`
- GitHub Actions run [#524](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53298887696) completed successfully on this exact Stage 4 branch head.
- All workflow steps passed, including formatting, dependency/IAVL recovery checks, validator genesis/startup/restart recovery, four-validator integration, evidence uploads, all-package tests, vet, and build.
- The run uploaded `hjc-four-validator-evidence` and `hjc-smoke-test-evidence` artifacts. They were available with a stated 14-day retention window when inspected.
- The same four-validator workflow was also independently exercised successfully in run [#574](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53327801703); this is supplementary evidence and does not replace the direct Stage 4 branch run.

Acceptance decision:
- Four independent validators, common genesis, connectivity, committed transaction/state agreement, snapshot/state-sync recovery into a clean fifth node, and recovery-state comparisons: **PASS** as asserted by the automated harness.
- Single-validator genesis, transaction/staking smoke test, restart recovery, and continued block production: **PASS** as asserted by CI.
- Formatting, package tests, static vetting, and build: **PASS** on the verified Stage 4 branch head.
- Stage 4 private-testnet acceptance: **COMPLETE**.

Scope boundary: this acceptance does not certify production validator-key custody, production peer admission, API exposure, TLS/authentication, firewall policy, public-network resilience, or launch readiness. Those remain outside Stage 4 acceptance and must be addressed by Stage 5 security review and Stage 6 launch readiness. Do not use real funds or expose validator keys based solely on this testnet result.

## Acceptance and safety rules

- A check is PASS only when the workflow executes it and asserts the expected result.
- Missing evidence is NOT VERIFIED, never PASS.
- Keep the passing migration branch unchanged; all Stage 4 changes belong on this branch and a reviewable pull request.
- Do not change the approved `cosmos` address prefix, `uhjc` denomination, six-decimal precision, or supply target.
- Do not describe the private testnet as production-ready. Do not use real funds or expose validator keys.
- Stage 4 is complete for the private-testnet scope recorded above. Preserve CI evidence and keep production security/launch claims separate.

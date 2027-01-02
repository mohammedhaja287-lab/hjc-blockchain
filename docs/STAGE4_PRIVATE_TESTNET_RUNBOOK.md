# Stage 4 private testnet verification runbook

Status: **in progress — implementation and execution pending**  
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

## Acceptance and safety rules

- A check is PASS only when the workflow executes it and asserts the expected result.
- Missing evidence is NOT VERIFIED, never PASS.
- Keep the passing migration branch unchanged; all Stage 4 changes belong on this branch and a reviewable pull request.
- Do not change the approved `cosmos` address prefix, `uhjc` denomination, six-decimal precision, or supply target.
- Do not describe the private testnet as production-ready. Do not use real funds or expose validator keys.
- Stage 4 remains incomplete until all nine requirements above pass in CI with retained artifacts.

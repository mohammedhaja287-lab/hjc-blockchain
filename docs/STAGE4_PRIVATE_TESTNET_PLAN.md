# HJC Stage 4 — Private Testnet

Status: **IN PROGRESS — multi-validator, discovery, load, and recovery checks verified; final upgrade/review items remain**
Starting point: Stage 3 code milestone, commit `25345593b5f7a41314ef750937c28237e3715991`
Branch: `stage-4-private-testnet`

Stage 4 is the private-testnet milestone defined in `docs/PROJECT_PLAN.md`. It validates the HJC application as a multi-validator network before the separate Stage 5 security-audit milestone. This plan uses the approved Stage 1 architecture direction and keeps all testnet-only values separate from production policy.

## 1. Recorded network direction

- Testnet chain ID: `hjc-testnet-1` (recorded in `docs/ARCHITECTURE_DECISIONS.md`).
- Native denomination: `uhjc`; display denomination `HJC`; 6 decimal places.
- Maximum supply: 21,000,000 HJC, enforced by Stage 3 code.
- Account/validator/consensus address prefix: `cosmos`.
- Initial block-time target: approximately 5 seconds, subject to measurement.
- Initial maximum block-size target: 4 MiB, subject to load testing.
- Use CometBFT P2P with configured persistent peers and seed-node discovery as appropriate.
- RPC/query access is read-only for testnet observers and restricted to loopback/private interfaces by default.
- Each local validator must have unique CometBFT P2P/RPC, gRPC, and pprof ports. Disable unused gRPC-Web and public API listeners.
- `allow_duplicate_ip=true` is permitted only for the same-host loopback CI mesh, where all nodes share 127.0.0.1; it is not a production default and must not be copied into production configuration without a separate security review.
- Validator signing keys must be test-only and generated locally. Never reuse or commit production keys.

These are testnet validation targets, not production endpoint, fee, validator, or allocation decisions.

## 2. Current repository findings

- The CI workflow currently creates one local validator, starts one daemon, sends a bank transfer, delegates and undelegates, restarts the daemon, and checks state/AppHash recovery.
- The repository had no multi-validator private-testnet generator, no per-node configuration generator, no persistent-peer topology, and no dedicated private-testnet CI job. The Stage 4 branch is adding these as test-only tooling.
- The application and daemon support genesis initialization and normal node startup, but the current CI smoke test uses `hjc-local-1` and a single node.
- Stage 3 automatic minting is disabled pending an explicitly approved HJC issuance/reward policy. Testnet validation must not silently re-enable inflation.

## 3. Proposed implementation sequence

1. **Testnet configuration separation**
   - Keep `hjc-local-1` as the single-node development/smoke-test chain.
   - Add a dedicated testnet profile using `hjc-testnet-1`.
   - Keep chain IDs, home directories, ports, peer IDs, and genesis files isolated per environment.
2. **Multi-validator genesis builder**
   - Build a reproducible script for four local test validators.
   - Generate fresh test-only node and validator keys.
   - Create a test-only genesis with explicitly labeled ephemeral allocations and one gentx per validator.
   - Validate HJC denom metadata, staking/mint denomination, exact mint maximum, aggregate supply cap, and collected gentx count before startup.
3. **Private peer topology**
   - Configure unique P2P/RPC ports per local node.
   - Build a persistent-peer mesh for the local testnet; add seed-node discovery only where it materially helps.
   - Bind RPC and administrative interfaces to loopback/private addresses; do not expose test validators publicly.
4. **Multi-node network test**
   - Start all validators and verify they join the same chain ID, exchange blocks, and converge on the same committed height and AppHash.
   - Submit a transfer and staking operations; query each node and compare committed state.
   - Verify supply remains within the HJC cap and automatic issuance remains disabled.
5. **Fault and recovery tests**
   - Restart individual validators and verify they rejoin without state divergence.
   - Disconnect/reconnect peers and verify recovery.
   - Exercise backup/recovery and a controlled validator failure scenario.
   - Test upgrade rehearsal only with a named test plan and test-only state; never invent a production upgrade plan.
6. **Measurements and operational notes**
   - Measure block interval, propagation, startup/restart time, and RPC responsiveness.
   - Compare measurements with the approximately 5-second / 4-MiB initial targets.
   - Record required monitoring, backup, validator-key custody, and incident-response procedures for the later security-audit stage.

## 4. Stage 4 acceptance criteria

- Four independent local validators initialize from one validated `hjc-testnet-1` genesis and reach consensus.
- All nodes report the expected chain ID and HJC denomination metadata.
- Nodes maintain configured private peer connectivity and converge on identical committed state.
- A transaction committed on one node is queryable on all nodes with matching balances and supply.
- Staking/delegation and unbonding work across the network.
- No node can exceed the 21,000,000 HJC supply cap; automatic minting remains disabled.
- Individual node restart and peer reconnect do not cause AppHash divergence or persistent state loss.
- RPC and administrative interfaces are not exposed to public network interfaces by default.
- The measured block interval and block-size settings are recorded; deviations from initial targets are documented rather than hidden.
- Test-only keys, genesis allocations, and peer endpoints are never represented as production configuration.

## 5. Explicit exclusions

- No mainnet launch, public RPC endpoints, production seed nodes, or production validator keys.
- No production genesis allocations, rewards reserve, inflation schedule, fee policy, or validator parameter choices.
- No production chain-ID change. The documented testnet ID is used only for this private testnet.
- No public sale or token distribution.
- No claim of independent security certification; that is Stage 5.

## 6. First Stage 4 task

Implement and test the reproducible four-validator local testnet genesis/configuration harness, then add a dedicated CI job that starts the network and verifies consensus, peer connectivity, transactions, staking, supply invariants, and restart recovery.


## 7. First Deliverable — Verified

Status: **PASS — four-validator local private testnet CI**

- Verification date: 2027-01-02.
- Commit: `b680e34872b3a0fbf530537424e5f4f82108bf08`.
- GitHub Actions run: [53229895051](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53229895051).
- All workflow steps passed: dependency resolution, shell syntax, daemon build, and four-validator testnet execution.

Observed results:

- Four validators reached height 6 on `hjc-testnet-1`.
- Every validator had three persistent peers and the same AppHash at height 6.
- Measured block interval between heights 5 and 6: **5,143 ms**, compared with the approximately 5,000 ms target.
- A bank transfer committed and recipient balances converged across all validators.
- Staking delegation and unbonding committed and were visible across the network.
- Total supply remained unchanged during the transfer, delegation, and unbonding tests.
- The remaining three validators continued committing blocks while validator 3 was offline.
- Validator 3 restarted, caught up, and all four validators converged at height 10.
- RPC/P2P listeners remained loopback-only; gRPC-Web was disabled; each node used separate RPC, P2P, gRPC, and pprof ports.

This verifies the first local multi-validator testnet milestone. It does **not** certify a public or production testnet.

## 8. Remaining Stage 4 Work

1. Dedicated CometBFT seed-node discovery passed CI run 53296866882: a fresh observer configured only with the seed address discovered 6 peers, synced to height 27, and matched the source AppHash.
2. Same-validator cold backup/restore and independent non-validator cold recovery passed CI run 53296866882, including AppHash, recipient balance, supply, fresh node/consensus identity, and catch-up comparisons.
3. Fresh non-validator CometBFT state-sync/snapshot bootstrap passed CI run 53296866882, including explicit snapshot-restored evidence, catch-up completion, and AppHash comparison.
4. Three batches of five transactions passed CI run 53296866882: 15 transactions committed across heights 9–24 in 76,588 ms, with convergence across all four validators. This is a bounded functional load sample, not a sustained capacity benchmark or throughput/SLA claim.
5. Document private RPC access, monitoring, validator-key custody, backups, and incident response.
6. Rehearse an approved test-only software upgrade without inventing a production plan name.
7. Run a final Stage 4 review and CI pass before declaring Stage 4 complete. A real two-binary software-upgrade rehearsal remains unverified: existing upgrade-keeper handler tests are not a substitute for upgrading a running testnet between versioned binaries. The repository currently has no released/tagged pair of distinct HJC application binaries to rehearse; do not mark this item complete using identical binaries or a fabricated production plan.

Production endpoints, production keys, token allocations, rewards, fees, and mainnet parameters remain out of scope.

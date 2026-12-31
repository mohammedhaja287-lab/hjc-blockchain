# HJC Network — Architecture Decisions

**Date:** 2027-01-01  
**Repository:** `mohammedhaja287-lab/hjc-blockchain`  
**Branch:** `migration/cosmos-sdk-cometbft`  
**Status:** Stage 1 (Research & Architecture) — Complete (architecture baseline approved)

## Confirmed decisions

1. **Project:** HJC Network, an independent blockchain with HJC as its native coin.
2. **Framework:** Cosmos SDK.
3. **Consensus engine:** CometBFT.
4. **Consensus mechanism:** Proof of Stake (PoS), approved by the project owner.
5. **Validator and delegation model:** Validators stake HJC to participate in securing the network; HJC holders may delegate HJC to validators.
6. **Staking rewards:** Validators receive staking rewards under network-defined rules.
7. **Slashing:** Validator misconduct may result in slashing (loss of a portion of staked tokens), under rules defined by the network.
8. **Native coin:** HJC (symbol: HJC).
9. **Base denomination:** `uhjc`.
10. **Precision:** 6 decimal places; `1 HJC = 1,000,000 uhjc`.
11. **Address prefix:** Keep the Cosmos SDK wallet address prefix `cosmos`.
12. **Mainnet chain ID:** `hjc-1`.
13. **Testnet chain ID:** `hjc-testnet-1`.
14. **Maximum supply target:** 21,000,000 HJC.
15. **Supply enforcement requirement:** The maximum supply must be enforced by blockchain consensus/application rules, not merely by a constant or wallet-side check.

## Approved architecture direction — detailed values still subject to validation

The project owner approved these recommendations as the starting architecture direction on 2027-01-01. They may be refined using compatibility checks, private-testnet measurements, security review, and explicit approval where a material policy change is required. Proposed numeric values below are initial targets, not claims of tested performance.

### Monetary policy and hard cap

- Maintain an absolute maximum supply of 21,000,000 HJC (21,000,000,000,000 `uhjc`).
- Recommended policy: no uncapped or perpetual inflation. Fund staking rewards from a finite, pre-authorized HJC rewards reserve and eligible transaction fees rather than creating unlimited new HJC.
- Record all genesis allocations, including any rewards reserve, in the genesis state; total genesis supply plus any later authorized issuance must never exceed the hard cap.
- Enforce the cap in application state transitions for every mint path, and add invariant and adversarial tests proving total supply cannot exceed the cap. A display constant or wallet check is insufficient.
- The allocation percentages, vesting schedule, fee distribution, and whether any fees are burned remain undecided.

### Block and transaction operation

- Approved initial target block interval: approximately 5 seconds, subject to private-testnet latency and validator performance measurements.
- Approved conservative initial maximum block size: 4 MiB, subject to load testing and review of the selected SDK/CometBFT release.
- Set a finite per-block gas limit and transaction-size limit before testnet launch; derive final values from benchmarks rather than guessing now.
- Enable transaction indexing and expose standard SDK query interfaces, with public RPC/API endpoints protected by rate limits and operational monitoring.

### Governance

- Use on-chain governance for parameter changes and treasury/community-pool decisions, subject to explicit authority boundaries.
- Approved initial voting period: 7 days.
- Approved initial quorum: 33.4% of eligible bonded voting power.
- Approved initial pass threshold: more than 50% of non-abstain voting power; proposed veto threshold: 33.4%.
- Governance must not be able to bypass the 21,000,000 HJC hard cap. Any change to monetary-cap enforcement would require a separately designed, transparent, explicitly approved upgrade process.

### Security and operations

- Require secure validator key custody, documented key rotation and recovery procedures, monitoring, backups, and incident response before mainnet.
- Use a private testnet to benchmark block settings, validate upgrades, exercise slashing/recovery scenarios, and test supply invariants.
- Use CometBFT P2P networking with configured persistent peers and seed nodes for peer discovery and connectivity.
- Provide public, read-only RPC/query access protected by rate limits, monitoring, and operational safeguards; keep administrative and validator interfaces private/restricted.
- Keep RPC, P2P, and validator operations hardened; never expose validator signing keys.

## Deferred implementation and deployment tasks

These are intentionally carried into implementation, private-testnet, or launch preparation. They do not block approval of the Stage 1 architecture baseline:

- Validator parameters (deliberately deferred as requested): minimum self-delegation, unbonding period, commission rules, validator-set limits, and detailed slashing parameters; finalize before validator launch.
- Detailed monetary implementation: genesis allocation amounts, reward-reserve size, vesting schedule, fee distribution, fee burning, and exact mint-path design; finalize before genesis/testnet.
- Benchmark-derived gas and transaction-size limits, plus validation of the proposed block-size and timing targets; finalize through load testing.
- Detailed governance authority boundaries and parameter configuration; configure and test before governance activation.
- Concrete seed/persistent-peer endpoints, production RPC URLs, address-prefix configuration details, and upgrade policy; supply during deployment preparation.
- Initial software version target: Cosmos SDK `v0.55.2` with CometBFT `v0.40.1`. Official Cosmos documentation lists SDK `0.55.x` and CometBFT `0.40.x` as the supported lines; SDK v0.55.2 release notes say to bump CometBFT to v0.40.1. Verify Ignite scaffold output and dependency resolution in the Codespace before pinning the application modules.

## Stage gate

Stage 1 architecture baseline is **complete** based on the project owner's blanket approval of the documented architecture recommendations on 2027-01-01. This is completion of research and architecture planning only; it does not claim that the Cosmos SDK application is built, compiled, tested, benchmarked, or security-audited. Deferred implementation and deployment tasks remain mandatory gates before testnet or mainnet milestones.

## Safety and migration note

This document records approved decisions separately from draft recommendations. It does not replace or delete the existing Go prototype, encrypted-wallet work, backup branch, or migration branch. Implementation and tests must be verified separately before being reported as complete.

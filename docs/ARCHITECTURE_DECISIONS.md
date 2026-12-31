# HJC Network — Architecture Decisions

**Date:** 2027-01-01  
**Repository:** `mohammedhaja287-lab/hjc-blockchain`  
**Branch:** `migration/cosmos-sdk-cometbft`  
**Status:** Stage 1 (Research & Architecture) — In progress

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
- Keep RPC, P2P, and validator operations hardened; do not expose validator signing keys or unrestricted administrative interfaces.

## Pending decisions

- Validator parameters (deliberately deferred for a later focused review): minimum self-delegation, unbonding period, commission rules, validator-set limits, and detailed slashing parameters.
- Detailed monetary implementation: genesis allocation amounts, reward-reserve size, vesting schedule, fee distribution, fee burning, and exact mint-path design.
- Benchmark-derived gas and transaction-size limits, plus validation of the proposed block-size and timing targets.
- Detailed governance authority boundaries and parameter configuration.
- Remaining network configuration: concrete seed/persistent-peer endpoints, RPC endpoint policy, address-prefix configuration details, and upgrade policy. The peer-discovery approach (CometBFT P2P with configured persistent peers and seed nodes) is approved; actual peer addresses will be supplied during deployment.
- Exact Cosmos SDK and CometBFT versions, selected only after verifying compatibility with the chosen scaffolding/toolchain and Go version.

## Stage gate

Stage 1 must remain **in progress** until the remaining architecture decisions are documented, compatibility is checked, and the stage gate is explicitly reviewed. Approved starting recommendations are not evidence of implementation or performance testing. Do not mark Stage 1 complete before that gate is satisfied.

## Safety and migration note

This document records approved decisions separately from draft recommendations. It does not replace or delete the existing Go prototype, encrypted-wallet work, backup branch, or migration branch. Implementation and tests must be verified separately before being reported as complete.

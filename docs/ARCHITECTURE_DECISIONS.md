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
12. **Maximum supply target:** 21,000,000 HJC.
13. **Supply enforcement requirement:** The maximum supply must be enforced by blockchain consensus/application rules, not merely by a constant or wallet-side check.

## Pending decisions

- Validator parameters, including minimum self-delegation, unbonding period, commission rules, and validator-set limits.
- Block timing, transaction limits, governance parameters, and network configuration.
- Detailed monetary issuance policy and exact implementation design for enforcing the 21,000,000 HJC cap.

## Stage gate

Stage 1 must remain **in progress** until the remaining architecture decisions are documented and approved. Do not begin Stage 2 or mark Stage 1 complete before that gate is satisfied.

## Safety and migration note

This document records approved architecture decisions only. It does not replace or delete the existing Go prototype, encrypted-wallet work, backup branch, or migration branch. Implementation and tests must be verified separately before being reported as complete.

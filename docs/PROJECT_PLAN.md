# HJC Blockchain - Development Plan

## 1. Project Identity
Name: HJC Network
Native Coin: HJC
Symbol: HJC

## 2. Monetary Policy
Maximum Supply: 21,000,000 HJC
Supply Limit: Enforced by blockchain code
Public Sale: Not planned yet

## 3. Technology
Blockchain Framework: Cosmos SDK
Consensus Engine: CometBFT
Programming Language: Go

## 4. Development Stages
Stage 1: Research and architecture
Stage 2: Build blockchain application
Stage 3: Implement HJC native coin
Stage 4: Private testnet
Stage 5: Security audits
Stage 6: Public launch review

## 5. Security
- Secure validator system
- Transparent transactions
- Fixed maximum supply
- Independent security review

## 6. Project Goal
Build an independent blockchain with HJC
as its native cryptocurrency.


## 7. Current Status (2027-01-02)

- Stage 1 — Research and architecture: complete.
- Stage 2 — Build blockchain application: complete and CI-verified.
- Stage 3 — Implement HJC native coin: code milestone complete and CI-verified on `stage-3-hjc-native-coin`; PR #1 remains open, draft, and unmerged.
- Stage 4 — Private testnet: in progress on `stage-4-private-testnet`. The four-validator local testnet milestone passed CI run [53229895051](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53229895051); peer discovery, backup/restore, state-sync, longer load tests, and operational hardening remain.
- Stage 5 — Security audits: pending.
- Stage 6 — Public launch review: pending.

Stage 3 completion does not mean production launch readiness. Production allocations, issuance/reward policy, fee/gas policy, and production chain ID remain explicitly deferred. Automatic minting stays disabled until issuance policy is approved.

# HJC Blockchain — Development Plan

## 1. Project identity

- Name: HJC Network
- Native coin: HJC
- Symbol: HJC
- Base denomination: `uhjc`
- Precision: 6 decimal places (1 HJC = 1,000,000 uhjc)
- Maximum supply: 21,000,000 HJC = 21,000,000,000,000 uhjc
- Account address prefix: `cosmos` (approved project decision)

## 2. Technology

- Blockchain framework: Cosmos SDK
- Consensus engine: CometBFT
- Primary language: Go

## 3. Development stages

| Stage | Deliverable | Status |
|---|---|---|
| 1 | Research and architecture baseline | COMPLETE |
| 2 | Cosmos SDK application foundation | COMPLETE |
| 3 | HJC native coin and consensus-enforced supply cap | COMPLETE |
| 4 | Four-validator private testnet and snapshot/state-sync recovery | COMPLETE — automated CI acceptance |
| 5 | Security remediation, adversarial testing, and audit | IN PROGRESS |
| 6 | Public launch readiness review | NOT STARTED |

Stage 4 completion is limited to its private-testnet implementation and automated acceptance evidence. It is not a production security certification.

## 4. Stage 5 workstreams

1. **Legacy wallet protection:** AES-256-GCM encrypted wallet envelope, PBKDF2-HMAC-SHA256 key derivation, restrictive atomic file persistence, bounded loading, and failure-injection tests. The legacy wallet is not the CometBFT validator key store.
2. **Wallet recovery guidance:** high-entropy password policy, offline backup and recovery, compromise response, and implementation limitations documented.
3. **Validator key custody:** CometBFT v0.40.1 source behavior reviewed. Production service identity, permissions, coordinated key/last-sign-state backup, isolated restore, single-signer enforcement, rotation, and remote-signer/HSM evidence remain operator tasks.
4. **Peer/API/transport security:** pinned CometBFT and SDK defaults reviewed. Actual production listener configuration, peer admission, TLS/authentication, gateway controls, and firewall evidence remain operator tasks.
5. **SDK transaction authorization:** standard SDK ante handler installed and regression checks added. Adversarial signed-transaction, signer, sequence/replay, fee/feegrant, gas, and CheckTx/FinalizeBlock tests remain open.
6. **Persistence and recovery:** Stage 4 snapshot/state-sync and restart recovery have automated test coverage. Production database backup/restore, chain-state verification, and coordinated validator signing-state recovery remain operator tasks.
7. **Final acceptance:** current-branch CI, deployment evidence, and independent security review required before Stage 5 closure.

## 5. Security and release policy

- Enforce the HJC maximum supply through application/consensus rules.
- Keep validator consensus keys separate from account keyring keys and legacy wallet keys.
- Never commit keys, seeds, passwords, or signer credentials.
- Do not expose RPC, REST, gRPC, profiling, or signer interfaces publicly without a separately reviewed security boundary.
- Do not launch publicly until Stage 5 findings are closed and Stage 6 is approved.

See [Stage 5 Security Audit](STAGE5_SECURITY_AUDIT.md) and [Stage 5 Operator Security Evidence Checklist](STAGE5_OPERATOR_SECURITY_CHECKLIST.md) for the current findings and acceptance evidence.

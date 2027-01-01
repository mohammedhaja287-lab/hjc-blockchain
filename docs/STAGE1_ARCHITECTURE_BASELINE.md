# HJC Stage 1 — Approved Architecture Baseline

Status: **COMPLETE — architecture and project decisions approved**
Review date: 2027-01-01

## Stage 1 scope

Stage 1 covers project definition, architecture selection, monetary-unit decisions, supply policy, and preservation of the existing prototype. It does not mean that the blockchain application, wallet, consensus runtime, testnet, or production network has already been implemented or tested. Those are later-stage deliverables.

## Approved decisions

| Area | Approved baseline |
|---|---|
| Project / network | HJC Network |
| Native asset | HJC |
| Symbol | HJC |
| Blockchain framework | Cosmos SDK |
| Consensus engine | CometBFT |
| Implementation language | Go |
| Base denomination | `uhjc` |
| Display denomination | `HJC` |
| Precision | 6 decimal places |
| Conversion | 1 HJC = 1,000,000 uhjc |
| Maximum supply | 21,000,000 HJC = 21,000,000,000,000 uhjc |
| Bech32 account prefix | `cosmos` |
| Supply policy | The maximum supply must be enforced by application/consensus rules, not merely by a constant or user-interface check. |
| Migration safety | Preserve the original HJC prototype; do not overwrite or discard it during the Cosmos SDK migration. |

## Stage 1 acceptance checklist

- [x] Define HJC project identity and native-coin purpose.
- [x] Select Cosmos SDK as the application framework.
- [x] Select CometBFT as the consensus engine.
- [x] Approve the six-decimal denomination and exact conversion.
- [x] Approve the 21-million-HJC maximum supply target.
- [x] Require supply-cap enforcement through application/consensus logic.
- [x] Approve and retain the `cosmos` address prefix.
- [x] Require preservation of the legacy prototype during migration.
- [x] Record the six-stage development plan in `docs/PROJECT_PLAN.md`.

## Boundaries and deferred decisions

- The development chain ID `hjc-local-1` is development-only; the production chain ID has not been selected.
- Stage 1 approval is an architecture baseline, not a security audit or implementation sign-off.
- Keeper-level supply enforcement, genesis validation, daemon operation, transactions, persistence, and restart recovery are Stage 2 implementation and verification concerns.
- Testnet operation, independent security review, and public launch approval remain later stages.

## Stage 1 result

**PASS — Stage 1 is complete as an architecture and decision phase.** All approved baseline decisions above are recorded here. This result must not be interpreted as proof that later implementation or launch-readiness work is complete.

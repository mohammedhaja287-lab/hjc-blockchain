# HJC Blockchain

Independent cryptocurrency blockchain project built with Cosmos SDK and CometBFT.

## Coin specifications

- Name: HJC
- Symbol: HJC
- Base denomination: `uhjc`
- Decimal places: 6 (1 HJC = 1,000,000 uhjc)
- Maximum supply: 21,000,000 HJC (21,000,000,000,000 uhjc)
- Account address prefix: `cosmos`
- Framework: Cosmos SDK
- Consensus: CometBFT

## Development stages

| Stage | Scope | Status |
|---|---|---|
| 1 | Architecture baseline | COMPLETE |
| 2 | Cosmos SDK application foundation | COMPLETE |
| 3 | HJC native coin and supply controls | COMPLETE |
| 4 | Private testnet and snapshot recovery | COMPLETE — automated CI acceptance |
| 5 | Security audit and remediation | IN PROGRESS |
| 6 | Launch readiness | NOT STARTED |

Stage 4 completion is limited to the private-testnet implementation and automated test evidence. It is not production security certification.

Stage 5 includes encrypted legacy-wallet storage, wallet failure/recovery tests, validator key custody, peer/API/transport security, and adversarial SDK transaction authorization tests. Production validator key custody and deployment network hardening require real operator configuration and isolated recovery evidence; these cannot be certified by source changes or CI alone.

## Vision

Build an independent blockchain with its own native cryptocurrency, wallets, validators, and block explorer. Security review and verified testing are required before public launch.

## Development principles

- Open-source and transparent
- Consensus-enforced monetary policy
- Secure key custody and recovery
- Test before public launch

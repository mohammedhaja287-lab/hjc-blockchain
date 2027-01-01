# HJC Cosmos SDK application scaffold

This directory is the new Cosmos SDK application boundary. The legacy
prototype remains at the module root and is not replaced by this scaffold.

## Pinned framework baseline

- Cosmos SDK: v0.55.2
- CometBFT: v0.40.1
- Go: 1.27.3 (project toolchain baseline)

## Approved HJC chain parameters

- Chain name: HJC
- Development chain ID: `hjc-local-1` (not a production chain ID)
- Bech32 account prefix: `cosmos`
- Base denomination: `uhjc`
- Display denomination: `HJC`
- Precision: 6 decimal places
- Maximum supply target: 21,000,000 HJC (21,000,000,000,000 uhjc)

## Important status

The constants in `chain_config.go` document the approved parameters. They do
not enforce the maximum supply. Consensus/application-level supply enforcement,
genesis validation, module wiring, CLI commands, and integration tests remain
required before this can be called a working HJC chain application.

The next implementation step is to wire the SDK runtime and standard modules
(auth, bank, staking, governance, mint, distribution, slashing, and upgrade),
then add the HJC supply constraint in application state-transition logic.

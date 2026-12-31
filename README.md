# HJC Blockchain

HJC Network is an independent blockchain project under development.

## Intended network design

- Network name: HJC Network
- Native coin: HJC
- Maximum supply target: 21,000,000 HJC
- Intended framework: Cosmos SDK
- Intended consensus engine: CometBFT
- Implementation language: Go

## Repository layout

- `hjc/` — intended canonical Cosmos SDK application.
- `hjc-chain/` — separate custom Go blockchain prototype; it is not the Cosmos SDK application and is not the canonical network implementation.

## Current development status

**Status: Development — private testnet operation has not yet been verified.**

The Cosmos SDK application scaffold and custom HJC module are present, but the native HJC coin policy and on-chain maximum-supply enforcement are not yet implemented or verified. The Cosmos SDK module also needs a successful build and test run before it can be considered operational.

Do not treat this repository as a production network, public testnet, or launch-ready cryptocurrency.

## Development principles

- Preserve existing data and source history.
- Verify builds and tests before declaring a stage complete.
- Enforce monetary policy in consensus-critical code, not documentation alone.
- Run a private testnet and independent security review before any public launch.

# SDK v0.55.x implementation reference

## Verified upstream reference

HJC pins Cosmos SDK v0.55.2. The matching upstream release branch is
[`release/v0.55.x`](https://github.com/cosmos/cosmos-sdk/tree/release/v0.55.x).

The reference application is
[`simapp/app.go`](https://github.com/cosmos/cosmos-sdk/blob/release/v0.55.x/simapp/app.go).
It constructs the BaseApp, codecs, KV stores, account/bank/staking/mint and
other keepers, module manager, module execution order, services, ante handler,
post handler, and genesis initialization.

The matching daemon entry point is
[`simapp/simd/main.go`](https://github.com/cosmos/cosmos-sdk/blob/release/v0.55.x/simapp/simd/main.go).

## Important version guard

Do not use the newer AppBuilder/depinject `app_config.go` / `app_di.go`
examples unless the pinned SDK release actually contains those APIs. The
v0.55.x SimApp directory has `app.go`, `genesis.go`, and `simd/`; it does
not have those newer DI files. HJC must compile against the pinned module
versions, not against examples from a different release.

## Required HJC adaptations

- Rename the application and daemon to HJC / `hjcd`.
- Configure account, validator, and consensus Bech32 prefixes consistently
  with the approved `cosmos` account prefix.
- Set `uhjc` as the bond/base denomination and register HJC display metadata
  with exponent 6.
- Keep the development chain ID `hjc-local-1` isolated from production
  network configuration.
- Install HJC's supply restriction on the constructed bank keeper.
- Verify genesis supply using the actual bank genesis state before InitGenesis.
- Audit mint, staking, distribution, governance, module-account, burn, and
  upgrade paths for any way to exceed the 21,000,000 HJC cap.
- Add executable daemon commands and end-to-end tests before declaring Stage 2
  complete.

This note records the verified implementation direction; it is not a claim
that the application or daemon already exists.

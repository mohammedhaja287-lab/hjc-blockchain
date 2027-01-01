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

## Implementation status

The constants, validation helpers, and BaseApp storage foundation are not yet a working chain. NewHJCBaseApp mounts the configured stores and streaming services, but it does not construct keepers or register module message services. The maximum supply is not yet consensus-enforced. Do not launch a network or fund accounts on the basis of this scaffold.

## SDK application architecture

The pinned v0.55.x SDK release includes the classic SimApp application
constructor pattern under `simapp/app.go`; the SDK release branch does not
provide the newer `app_config.go` / `app_di.go` layout described in some
newer documentation. HJC implementation must follow the exact v0.55.x APIs
and use the release's SimApp as the reference, rather than copying APIs from
another SDK release.

The implementation sequence is:

1. BaseApp, codecs, KV-store keys, deterministic store mounting, and streaming
   service registration are scaffolded. Account and bank keeper construction is
   now provided by NewHJCCoreKeepers; its returned bank keeper has the HJC mint
   restriction installed. Still required: integrate these keepers into the
   HJCApp constructor, add staking/mint/distribution/slashing/governance/upgrade
   keepers, module manager, message services, ante/post handlers, and genesis
   lifecycle.
2. Install the HJC mint restriction on the actual bank keeper and audit every
   supply-changing path, including minting and module-account operations.
3. Validate aggregate bank genesis balances and total supply before genesis
   state is committed.
4. Add the `hjcd` daemon CLI, node-home defaults, chain initialization,
   genesis commands, and start command.
5. Add app construction, genesis, transaction, supply-cap, restart/recovery,
   and multi-node integration tests.
6. Commit generated dependency checksums and require CI to format, build, vet,
   and test the complete application.

## Safety boundaries

- Keep the legacy prototype at the module root unchanged.
- `hjc-local-1` is development-only; production chain ID remains undecided.
- The `cosmos` account prefix is approved and must not be changed without
  explicit approval.
- A helper test passing does not prove consensus enforcement. Stage 2 cannot
  be marked complete until the real app, daemon, genesis path, and integration
  tests pass.

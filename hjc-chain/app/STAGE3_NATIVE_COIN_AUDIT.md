# HJC Stage 3 — Native Coin Implementation Audit

Status: **IN PROGRESS — baseline inspection only**
Branch: `stage-3-hjc-native-coin`
Starting point: Stage 2 verified baseline commit `54db550283133b2d95ba7677f7a4e24edcbc1539`
Roadmap objective: implement HJC as the chain's native coin.

## 1. Fixed, approved parameters

- Chain name: HJC.
- Base denomination: `uhjc`.
- Display denomination: `HJC`.
- Precision: 6 decimal places (1 HJC = 1,000,000 uhjc).
- Maximum supply: 21,000,000 HJC = 21,000,000,000,000 uhjc.
- Account, validator, and consensus Bech32 prefix: `cosmos` (approved; do not change).
- `hjc-local-1` is development-only, not a production chain ID.

These are existing approved decisions, not new policy choices.

## 2. Existing implementation found

- `app/chain_config.go` defines the name, development chain ID, `uhjc` base denom, `HJC` display denom, exponent 6, and maximum supply in base units.
- `app/denom_metadata.go` constructs valid bank denomination metadata for `uhjc` and `HJC`; its current unit test validates the helper output.
- `app/bank_genesis_supply.go` validates aggregate `uhjc` balances in bank genesis.
- `app/mint_restriction.go` and `app/bank_keeper_restriction.go` enforce the supply ceiling on the bank keeper mint path.
- Stage 2 end-to-end CI verified a real bank transfer, fee accounting, supply cap behavior, validator genesis, daemon startup, restart recovery, tests, vet, and build. See [run #181](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53186380813).

## 3. Stage 3 gaps to close

1. **Native denomination registration:** trace the actual default-genesis and InitGenesis path; verify that HJC denomination metadata is included in committed bank state and is returned by the bank metadata query. A helper test alone is not enough.
2. **Native staking denomination:** inspect generated staking genesis and prove the bond denomination is `uhjc`; verify validator creation, delegation, unbonding, and staking queries use the same base unit. Do not assume the SDK default is correct.
3. **Native mint/reward denomination:** inspect mint genesis parameters and actual issuance path. Verify every HJC issuance is denominated in `uhjc` and remains under the already-tested cap. Do not silently change issuance or inflation parameters.
4. **Fees and gas denomination:** prove a real transaction can pay fees in `uhjc`, queries and CLI examples consistently use `uhjc`, and minimum-gas-price configuration is explicit for the test network. Do not invent a production fee schedule.
5. **Genesis allocation and distribution:** specify and test a deterministic initial HJC allocation only after the allocation policy is explicitly approved. Current repository evidence does not define an approved distribution among founders, validators, community, treasury, or other recipients.
6. **End-to-end native coin acceptance:** test genesis metadata, balances, transfers, fees, staking, mint/reward denomination, supply queries, and max-supply rejection together on a fresh temporary chain; retain green CI evidence.

## 4. Decisions intentionally not invented

The current project plan fixes the 21-million maximum but does not define:
- initial allocation amounts or recipient categories;
- whether any public sale or premine exists (the project plan says public sale is not planned yet);
- long-term inflation, block rewards, or issuance schedule;
- production minimum gas prices or transaction fee schedule;
- production chain ID.

Do not set these values by guesswork. Keep development defaults clearly marked as development-only and preserve the fixed maximum supply.

## 5. Acceptance rule

Mark Stage 3 complete only when the native `uhjc` denomination is wired into actual genesis/runtime state, staking and fees are proven to use `uhjc`, any issuance path is tested against the 21-million-HJC cap, and the complete native-coin integration suite passes. An audit document or helper-only test does not count as completion.

## 6. First implementation action

Start with a narrow integration change for denomination metadata: register the existing `HJCDenomMetadata()` in the actual bank genesis state created by the daemon's `hjcd init` flow, then verify it through a running node's bank metadata query. Keep this isolated from allocation and inflation policy decisions.

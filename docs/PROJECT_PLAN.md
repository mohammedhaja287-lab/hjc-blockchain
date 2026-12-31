# HJC Blockchain — Development Plan

## 1. Project identity

- Network name: HJC Network
- Native coin: HJC
- Symbol: HJC

## 2. Monetary policy target

- Maximum supply target: 21,000,000 HJC.
- The limit must be enforced by consensus-critical application code.
- Public sale: not planned.
- Approved denomination: `uhjc` (base denomination).
- Approved display precision: 6 decimal places (`1 HJC = 1,000,000 uhjc`).
- The Cosmos SDK bond denomination is configured as `uhjc`; bank denomination metadata and consensus-critical 21,000,000 HJC supply-cap enforcement still need implementation and tests.

The base denomination, display precision, and private-testnet chain ID are selected as stated above.



### Temporary issuance safety restriction

- The Cosmos SDK automatic `x/mint` begin-block issuance function is disabled in the app wiring until HJC has a complete, tested supply policy and consensus-enforced cap.
- This is a conservative temporary restriction, not a completed 21,000,000 HJC supply cap. Genesis supply validation and enforcement across every possible issuance path remain required. The chain must not be treated as launch-ready until those controls and tests are complete.

### Approved Stage 1 design defaults

- Private testnet: use test-only HJC balances for three validators. These balances must not be represented as a public-network allocation.
- Public launch: no premine or public distribution is approved at this stage; the public genesis allocation remains undecided.
- Minting: unrestricted minting is not permitted. Any issuance mechanism must enforce the 21,000,000 HJC maximum in consensus-critical application code, with tests covering all issuance paths, before it is enabled.
- Validator setup: begin private-testnet planning with three validators. Final validator economics, staking parameters, and production validator policy remain subject to review.
- Existing Alice/Bob and validator balances in `hjc/config.yml` are scaffold examples only; they are not an approved token allocation or proof of supply-cap compliance.

These defaults do not finalize genesis. Initial public distribution, detailed mint/burn rules, and remaining staking/genesis parameters still require implementation, testing, and any further necessary approval. A value written in this plan is not proof that the supply limit is enforced.

## 3. Intended technology

- Canonical application: Cosmos SDK in `hjc/`.
- Consensus engine: CometBFT.
- Language: Go.
- `hjc-chain/` is a separate prototype and is not the canonical network implementation.

## 4. Development stages and current evidence

1. **Research and architecture — COMPLETE (DESIGN BASELINE)**
   - Canonical implementation: Cosmos SDK application in `hjc/`, using CometBFT consensus; `hjc-chain/` remains a separate prototype and is not canonical.
   - Private-testnet chain ID: `hjc-testnet-1`.
   - Account address prefix: `cosmos`; coin type: 118.
   - Native coin: HJC; base denomination: `uhjc`; display precision: 6 decimals (`1 HJC = 1,000,000 uhjc`).
   - Monetary target: maximum supply 21,000,000 HJC. Automatic `x/mint` issuance remains disabled as a temporary precaution; the consensus-enforced cap is a Stage 3 implementation and test requirement.
   - Private testnet: begin with three validators and clearly labelled test-only balances. These balances are not a public allocation.
   - Public launch: no premine or public distribution is approved. Public genesis allocation is intentionally deferred; no public launch or distribution may occur until separately reviewed and approved.
   - Issuance: unrestricted minting is prohibited by policy. Any future issuance path must enforce the supply cap in consensus-critical code and have tests covering all paths.
   - Staking/validators: three-validator private-testnet topology is the planning baseline. Validator economics, staking parameters, production validator count, governance, and operational policies must be validated before public launch; they are not guessed here.
   - Genesis: testnet genesis may use disposable test allocations only. Public genesis parameters remain a launch gate, not a reason to invent a public token allocation during architecture.
   - Scope boundary: this stage records the agreed design baseline only. It does not claim that the app builds, the coin cap is implemented, or a testnet operates; those are verified in later stages.

2. **Build blockchain application — IN PROGRESS / BLOCKED**
   - Application and node command scaffolding exist in `hjc/`.
   - The tracked tree contains the HJC module `.proto` definitions, but generated protobuf Go files were not present in the inspected source tree.
   - The repository's root Go workflow now has a separate canonical-app job; it uses the Go version declared by `hjc/go.mod` and attempts dependency tidying, node build, unit tests, and vet.
   - The canonical job is not passing yet. `go mod download all` succeeds, but the node build reports that `go.mod` needs updates. Running `go mod tidy` then fails while resolving tool/test dependencies: the selected golangci-lint dependency expects a `github.com/nunnatsa/ginkgolinter/types` package that is absent from the selected module version, and a libp2p QUIC test dependency requests `github.com/quic-go/quic-go/integrationtests/tools/proxy`, which is absent from the selected quic-go version.
   - Because dependency tidying fails, the canonical node build, unit tests, and vet have not run. The separate `hjc-chain/` prototype checks pass but do not validate the canonical app.
   - The tool dependency versions and libp2p/quic-go compatibility must be resolved without weakening or hiding dependency checks; generated protobuf code must also be produced and checked in if required by the app.
   - Stage 2 cannot be marked complete until the canonical app builds, its tests and vet pass, and the same process is reproducible in the development environment.

3. **Implement HJC native coin — NOT COMPLETE**
   - The standard Cosmos SDK bank module is configured.
   - The custom `x/hjc` module currently contains parameter scaffolding, not a complete native-coin implementation.
   - The target maximum supply of 21,000,000 HJC is not yet enforced by the inspected application code.
   - The denomination and precision are approved; bank denomination metadata, genesis allocation, minting policy, and supply-cap enforcement design remain to be implemented and tested.

4. **Private testnet — NOT VERIFIED**
   - Testnet command scaffolding exists.
   - No evidence currently establishes that a private multi-validator network has been started and successfully operated.

5. **Security audits — IN PROGRESS**
   - The separate `hjc-chain/` prototype has prior test and audit work.
   - That work does not certify the Cosmos SDK application or the complete HJC network.

6. **Public launch review — NOT STARTED**
   - Requires successful application builds, enforced monetary policy, repeatable private-testnet operation, operational procedures, and independent security review.

## 5. Security and release gates

- Do not claim a stage is complete without reproducible evidence.
- Do not launch or distribute a public network until the private testnet and independent security review pass.
- Protect validator keys and operator credentials.
- Validate genesis supply and all mint/burn paths.
- Keep application state changes deterministic and covered by tests.

## 6. Project goal

Build an independent blockchain with HJC as its native cryptocurrency. Production readiness must be demonstrated by code, tests, testnet evidence, and independent review—not by project descriptions alone.

# Stage 5 Security Audit — Interim Review

Date: 2027-01-02
Branch: `stage5/encrypted-wallet-remediation`
Pull request: #4 — Stage 5 encrypted legacy wallet storage and prototype isolation

## Scope and evidence

This is a source-level interim review, not a production security certification. GitHub Actions run #565 (`53326354068`) completed successfully for commit `81ce7dbb9a3dda433a183332bcf677fc161a64b4`; run #566 (`53326360544`) also completed successfully for the subsequent PR head `e042a67d70bef7594745910131095dada09da7c0`. The successful workflow includes formatting, committed dependency/IAVL checks, validator genesis/startup/restart recovery, the four-validator integration harness, full HJC package tests, race tests, `go vet`, and build. Run #565 verifies the wallet write/close/rename/directory-sync failure-injection tests; run #566 verifies the subsequent audit/documentation commit.

The dependency manifest is present in the inspected branch: `hjc-chain/go.sum` exists (blob `9793194d2d41efec1241d86c187f827b29d5a47b`). The previous review statement that this file was missing was stale and is corrected here. CI is being tightened to require both committed manifests and fail if `go mod tidy` modifies either one.

## Observed safeguards

- Wallet private-key JSON is encrypted with AES-256-GCM.
- Key derivation uses PBKDF2-HMAC-SHA256 with a random 16-byte salt and 600,000 iterations.
- GCM uses a fresh random nonce and fixed version-specific additional authenticated data.
- Wallet writes use a same-directory temporary file, mode 0600, file sync, atomic rename, and containing-directory sync.
- Loading uses a 1 MiB bounded read and checks envelope version, salt and nonce lengths, authentication, key-pair consistency, and address derivation.
- The loader rejects legacy plaintext wallet JSON.
- Tests cover round-trip, wrong password, tampering, file permissions, short passwords, plaintext rejection, malformed envelopes, oversized files, existing-file replacement, and message signatures.
- The root-level legacy executable exits with a warning and directs operators to `./cmd/hjcd`.

## Application and node source review

The following are source-level findings from the HJC SDK application and daemon on the Stage 5 branch; they are not a substitute for adversarial or deployment testing:

- `NewHJCCoreKeepers` applies `EnforceHJCSupplyCap` to the bank keeper before returning it. The application passes this same restricted keeper to staking, mint, distribution, governance, and other bank-using modules. The core-keeper integration test exercises the production constructor and verifies exact-cap success and above-cap rejection.
- `NewHJCInitChainer` is installed through `BaseApp.SetInitChainer`. It validates bank supply, staking bond denomination, mint denomination and mint maximum, and HJC denomination metadata before calling module `InitGenesis`.
- The module manager enforces an explicit allowlist of SDK modules and checks the configured lifecycle order. Its construction rejects additional, unreviewed modules.
- The application installs the SDK `ante.NewAnteHandler` with the account keeper, restricted bank keeper, sign-mode handler, feegrant keeper, and default signature gas consumer. This is a source-level confirmation of standard SDK transaction checks, not proof of every replay/authorization edge case.
- The daemon exposes the SDK `keys.Commands()` without setting or enforcing a specific keyring backend in HJC command code. It uses CometBFT `DefaultConfig()` through the server config pre-run handler. No HJC-owned validator-key policy, backend restriction, file-permission audit, backup/rotation procedure, remote signer/HSM deployment, peer admission policy, or firewall/transport hardening was established by the reviewed source. Operators must not treat the presence of the SDK keyring CLI as proof of secure validator key custody.
- `RegisterAPIRoutes` registers transaction, CometBFT, node, module gateway, and Swagger routes. The source confirms route registration but does not establish the deployed API listener binding, TLS termination, authentication, reverse-proxy controls, or network exposure. Those require a deployment configuration review.

## Open security work — not passed

1. **Password strength and lifecycle:** A 12-byte minimum is only a length check, not an entropy guarantee. Document a high-entropy passphrase policy, secure offline backup/recovery and rotation, and never log or persist passwords. Converting `[]byte` to `string` creates an immutable password copy that cannot be explicitly zeroed.
2. **Write-failure safety:** Deterministic write, close, rename, and directory-sync failure-injection tests have now been added. They assert that write, close, and rename failures preserve the previous wallet, while a directory-sync failure returns an error after the replacement is already visible. These tests passed in CI run #565.
3. **Production validator key custody:** This encrypted legacy wallet is not the CometBFT validator signing-key lifecycle. The daemon exposes the SDK keyring CLI but does not enforce a backend policy in HJC code. Select and document an appropriate production backend, verify on-disk permissions and host isolation, establish encrypted offline backups and tested recovery, define rotation/compromise procedures, and assess a remote signer/HSM. Keep this item open until deployment configuration and recovery tests exist.
4. **Peer, API, and transport security:** No HJC-specific peer allowlist/admission mechanism or hardened transport/firewall policy was established. Review CometBFT node identity and peer connection policy, validator admission, exposed P2P/RPC/REST/gRPC listeners, TLS/authentication at API boundaries, and firewall rules using the actual deployment configuration. Default configuration and successful four-validator tests do not prove production peer authentication.
5. **Application-level security:** The supply-cap keeper wiring and exact-cap/over-cap integration test are source-verified; the init chainer is installed and validates genesis before module initialization; the standard SDK ante handler is installed. Remaining work is end-to-end testing of transaction authorization, sequence/replay protection, fee and signature edge cases, state-recovery failure modes, and custom/upgrade paths for supply mutation bypass. Do not infer these controls from the disabled legacy prototype.

## Interim disposition

- Encrypted legacy wallet source and existing CI coverage: **PASS for the inspected PR head; independent security review still required**.
- Legacy executable isolation: **PASS for source/CI checks**.
- Committed dependency checksum baseline and reproducibility enforcement: **PASS in CI run #565**.
- Password/recovery operational guidance: **DOCUMENTED; code-level password-memory limitation remains REVIEW**.
- Deterministic write/close/rename/directory-sync failure tests: **PASS in CI run #565**.
- Follow-up audit commit: **PASS in CI run #566**.
- Validator key custody: **REVIEW** — the SDK keyring CLI is exposed, but HJC does not select/enforce a production backend or document a verified operational key lifecycle.
- API exposure: **REVIEW** — application routes are registered, but listener binding, TLS, authentication, and network exposure must be verified in deployment configuration.
- Cosmos SDK supply-cap wiring and genesis guard installation: **SOURCE REVIEW PASS + integration test PASS**; transaction authorization/replay edge cases and recovery review: **REVIEW**.
- Overall Stage 5: **NOT YET VERIFIED**.

Keep PR #4 in draft and do not describe HJC as production-ready. Complete the remaining reviews before Stage 5 acceptance. CI runs #565 and #566 passed, but CI success alone does not establish production security. The latest audit-only commit still requires its own CI result.

## CI #574 and validator deployment review (2027-01-02)

GitHub Actions run [#574](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53327801703) completed successfully on the current Stage 5 head `a9ae7b60f509175cbc5f5a1e4e1c4c88c4b14f12`. Every job step passed: formatting; committed dependency and IAVL recovery checks; checksum verification; single-validator genesis, daemon startup, and restart recovery; four-validator integration and evidence uploads; all-package tests; race tests; vet; and build. This verifies the checks actually executed by this workflow, not production key custody or network hardening.

The current four-validator harness creates four independent node homes and verifies that each has a distinct `priv_validator_key.json` and `node_key.json` by comparing file hashes. It configures explicit persistent peers, binds test RPC listeners to loopback, and binds test P2P listeners to `0.0.0.0`; it also enables `allow_duplicate_ip` for multiple local test nodes. All four nodes use the SDK test keyring backend for account keys. These are deliberate local integration-test settings, not production deployment settings. The harness does not verify production validator-key file permissions, encrypted/offline backup and restore, rotation/compromise response, remote signer/HSM operation, peer admission controls, TLS, or production firewall policy.

The single-validator CI smoke test also creates account keys with `--keyring-backend test` and uses a local temporary node home. Its successful restart-recovery assertions do not establish that production consensus signing keys can be securely backed up or recovered. Account keyring material and CometBFT consensus private-validator keys are separate key domains and must be reviewed separately.

### Updated disposition

- CI run #574 on the current PR head: **PASS** for all workflow steps listed above.
- Four-validator key uniqueness and test topology: **PASS** for the harness assertions only.
- Production validator key custody, permissions, backup/recovery, rotation, and remote signing: **REVIEW / NOT VERIFIED**.
- Production peer admission, API exposure, TLS/authentication, and firewall controls: **REVIEW / NOT VERIFIED**.
- Overall Stage 5: **NOT YET VERIFIED**. PR #4 remains draft and unmerged; no production-readiness claim is made.

## CometBFT v0.40.1 validator-key source review (2027-01-02)

The HJC module pins `github.com/cometbft/cometbft v0.40.1`. The daemon's `PersistentPreRunE` calls `server.InterceptConfigsPreRunHandler(..., cmtcfg.DefaultConfig())`; HJC does not override CometBFT's validator-key settings or enforce a production signing mode.

Review of the matching CometBFT v0.40.1 source establishes:

- `priv_validator_key_file` defaults to `config/priv_validator_key.json`; the file stores the validator private key in its JSON `priv_key` field. CometBFT writes it atomically with mode `0600`.
- `priv_validator_state_file` defaults to `data/priv_validator_state.json`. The persisted last-sign state contains height/round/step and the last signature/sign bytes; CometBFT documents this state as protection against double-signing, including a crash after signing but before the consensus message is processed. It is also written atomically with mode `0600`.
- `priv_validator_laddr` defaults to empty. CometBFT supports an external PrivValidator process through this listener setting; this is a configuration capability, not proof that HJC has deployed or tested a remote signer or HSM.
- CometBFT's generated config directories use mode `0700`. This does not prove the permissions, ownership, encryption, backup, or host isolation of an operator's deployed node home.

Matching upstream source references: [CometBFT v0.40.1 config defaults](https://github.com/cometbft/cometbft/blob/v0.40.1/config/config.go), [generated config template](https://github.com/cometbft/cometbft/blob/v0.40.1/config/toml.go), and [FilePV persistence and signing-state logic](https://github.com/cometbft/cometbft/blob/v0.40.1/privval/file.go).

### Validator custody implications and required evidence

The consensus private key and its last-sign state are distinct from the Cosmos SDK account keyring and from the encrypted legacy HJC wallet. Protecting only the private key is insufficient: a stale or missing signing-state restore can undermine CometBFT's double-sign protection. Production backups must therefore be designed and tested as a coordinated recovery procedure for the key, signing state, node identity, and chain data, with an explicit rule preventing two active signers for one validator identity. Never restore a validator onto a second live node or reset its signing state as a routine recovery step.

Before production validator custody can pass, obtain deployment-specific evidence for: (1) dedicated non-root service identity and restrictive ownership/modes for the node home and secret files; (2) encrypted, access-controlled, offline backups and a restore drill on an isolated non-signing environment; (3) preservation and consistency of last-sign state across crash/recovery; (4) documented key generation, rotation, compromise, and validator replacement procedures; and (5) network isolation of any external signer endpoint. Evaluate remote signing/HSM only after selecting a supported signer and validating its compatibility and operational recovery model. No production key, seed, or secret should be committed to this repository or CI artifacts.

**Disposition:** source-level behavior is now verified against the exact CometBFT version. Production permissions, backup/recovery, single-signer enforcement, remote signer/HSM, and operational drills remain **REVIEW / NOT VERIFIED**. This source review does not close the production validator-key custody finding.

## Default RPC/API listener review — pinned SDK versions (2027-01-02)

The repository pins Cosmos SDK v0.55.2 and CometBFT v0.40.1. Reviewing their matching default configuration source gives the following baseline; these are library defaults, not a substitute for inspecting an actual operator's generated `app.toml` and `config.toml`:

- CometBFT RPC defaults to `tcp://127.0.0.1:26657`, with empty CORS origins, TLS certificate/key unset, and unsafe RPC commands disabled. Its P2P listener defaults to `tcp://0.0.0.0:26656`, peer exchange enabled, strict address-book routing enabled, and duplicate-IP allowance disabled.
- Cosmos SDK REST API defaults to disabled at `tcp://localhost:1317`; Swagger is disabled and unsafe CORS is disabled. SDK gRPC defaults to enabled at `localhost:9090`, and gRPC-Web defaults to enabled (using the API server address). The SDK API config source explicitly notes that TLS/proxy configuration is not implemented there. The default query gas limit is zero/unbounded, and the source warns that public RPC nodes serving untrusted clients should set an explicit limit.
- HJC registers API routes in its application, but route registration alone does not enable REST or determine which interfaces the deployment exposes. The actual generated node configuration and network/firewall policy must be reviewed for each production role.

The four-validator test harness deliberately overrides the CometBFT P2P listener to `0.0.0.0` for local multi-node connectivity, keeps RPC on loopback, and enables `allow_duplicate_ip` to allow four local nodes on one host. These settings must not be copied into production as a blanket profile. In production, expose only required P2P ports to the intended network; keep CometBFT RPC, REST, gRPC, gRPC-Web, profiling, and signer interfaces private unless a separately reviewed gateway is required. Where external query access is needed, place it behind a hardened proxy/API gateway with TLS, authentication/rate limiting as appropriate, explicit query-gas limits, and firewall restrictions. Do not rely on CORS as authentication.

Matching upstream source references: [CometBFT v0.40.1 default RPC/P2P config](https://github.com/cometbft/cometbft/blob/v0.40.1/config/config.go) and [Cosmos SDK v0.55.2 server defaults and listener config](https://github.com/cosmos/cosmos-sdk/blob/v0.55.2/server/config/config.go).

**Disposition:** the pinned-library defaults and test-harness overrides are source-verified. No production node-home configuration, deployed listener inventory, TLS termination, API authentication, rate limits, or firewall policy has been provided or verified. Production peer/API/network security remains **REVIEW / NOT VERIFIED**.

## Cosmos SDK transaction authorization and replay review (2027-01-02)

The Stage 5 branch's `initializeHJCModuleManager` constructs the SDK `ante.NewAnteHandler` and installs it on BaseApp with the HJC account keeper, supply-restricted bank keeper, configured sign-mode handler, feegrant keeper, and `ante.DefaultSigVerificationGasConsumer`. This confirms that the daemon's BaseApp is wired to the standard Cosmos SDK ante pipeline rather than bypassing transaction ante processing. The source also installs the SDK post-handler.

The application constructor and module wiring were inspected at PR head `ce532769179f2dadde4efe81c07ffec6e3b6ebfb`. The HJC application test inventory does not show dedicated adversarial ante/transaction tests for invalid signatures, wrong signer, sequence mismatch, replayed sequence, insufficient fees, feegrant edge cases, or signature-gas exhaustion. The repository's Stage 2 end-to-end run #180 documents a successful committed `hjcd tx bank send` and expected fee deduction (1 uhjc), but a successful transfer does not test rejection paths. The legacy prototype's signed-transaction tests are separate from the Cosmos SDK transaction pipeline and are not counted as evidence for SDK ante security.

### Required follow-up tests

1. Submit a correctly signed SDK transaction and verify expected state change and sequence increment.
2. Reject a tampered signature, wrong signer/public key, and malformed sign document.
3. Reject stale/replayed sequence and future sequence; verify failed transactions do not mutate balances or sequence unexpectedly.
4. Reject insufficient fees and invalid fee denominations; verify feegrant authorization, allowance exhaustion, and revoked/expired allowance behavior.
5. Exercise signature gas limits and ensure expensive/malformed signatures fail safely.
6. Verify CheckTx/FinalizeBlock behavior for duplicate transaction delivery and restart/replay scenarios against the pinned SDK/CometBFT versions.

**Disposition:** SDK ante-handler installation: **SOURCE REVIEW PASS**. Successful transfer/fee smoke test: **HISTORICAL INTEGRATION TEST PASS** (run #180). Adversarial signature, signer authorization, sequence/replay, feegrant, and signature-gas rejection tests: **REVIEW / NOT VERIFIED**. Do not mark application transaction security as passed until the negative-path tests run on the current branch and their CI results are recorded.


## Transaction authorization test progress (2027-01-02)

A focused regression assertion was added to
`hjc-chain/app/app_integration_test.go`: construction of the complete HJC
application must expose a non-nil SDK `BaseApp.AnteHandler()`. This protects
against accidentally removing the standard authentication/fee ante pipeline.
The change is commit `707de19`; its CI result must be checked before this
assertion is counted as passed.

This is a wiring regression test only. It does **not** yet exercise valid or
invalid signed transactions, wrong signers, malformed signatures, sequence
replay, fee insufficiency, feegrant edge cases, signature gas exhaustion, or
CheckTx/FinalizeBlock replay behavior. Those remain **REVIEW / NOT VERIFIED**.


### Additional ante-pipeline negative test (2027-01-02)

Commit `8527a77` adds
`TestHJCAnteHandlerRejectsNonSignableTransactionType`. It constructs the real
HJC application, invokes its installed SDK ante handler, and checks that a
transaction which does not implement the SDK signature-verifiable transaction
interface is rejected by the ante pipeline. CI is pending for this commit.

This test does **not** prove rejection of a forged signature on an otherwise
well-formed SDK transaction, nor signer mismatch, sequence replay, insufficient
fees, feegrant policy, signature gas exhaustion, or CheckTx/FinalizeBlock
replay behavior. Those remain **REVIEW / NOT VERIFIED**.


## Current branch checkpoint (2027-01-02)

Latest code/test commit: `305497dc9fdeb61cb018090dcd487b3964b400e0`.

- The app integration test continues to assert that the constructed HJC BaseApp has a non-nil SDK ante handler.
- The negative-path regression test now invokes the Cosmos SDK `SetPubKeyDecorator` directly and verifies that a transaction implementing the basic SDK transaction interfaces, but not the SDK signature-verifiable interface, is rejected before the next decorator is called. This is a narrow SDK decorator test; it is **not** a forged-signature, signer-mismatch, replay, fee, feegrant, or full transaction-pipeline adversarial test.
- `README.md` and `docs/PROJECT_PLAN.md` now reflect Stage 4 complete, Stage 5 in progress, and Stage 6 not started.
- `docs/STAGE5_OPERATOR_SECURITY_CHECKLIST.md` records the deployment evidence required to close validator custody, network/API exposure, transaction authorization, and production recovery findings.
- The earlier formatting failure was corrected. The protobuf direct dependency and `go.mod` tidy ordering were also corrected after CI exposed them.

CI evidence:
- Run #597 (commit `65b05d6f49f3fcd9208e4b9e4c59f692f950c6d4`) has passed formatting, dependency reproducibility/checksum verification, IAVL recovery, validator genesis/startup/restart recovery, four-validator integration, evidence uploads, and all-package tests. Race tests were still running when this checkpoint was written; vet and build were pending.
- Run #599 (latest test commit `305497dc9fdeb61cb018090dcd487b3964b400e0`) passed setup and formatting and was still running its dependency/IAVL step when checked. Do not mark the latest branch head fully CI-verified until this run completes.
- Earlier runs #590/#591 failed at formatting; #594 and #596 exposed dependency-manifest tidy issues. These were investigated and corrected rather than counted as passing.

No production deployment configuration files (`app.toml`, `config.toml`, deployment manifests, or firewall policy) are present in the Stage 5 branch tree. Therefore production validator-key custody, deployed listener exposure, TLS/authentication, peer admission, and production backup/restore remain **REVIEW / NOT VERIFIED**. The repository cannot provide evidence for an operator environment it does not contain.

**Current disposition:** Stage 5 remains **IN PROGRESS — code remediation and automated test coverage have advanced, but SDK adversarial transaction cases, production deployment evidence, and independent security acceptance remain open.** Keep PR #4 draft and unmerged. Do not claim production readiness.


## SDK ante security tests — verified scope update (2027-01-02)

The new `hjc-chain/app/transaction_ante_security_test.go` suite exercises
the actual HJC application's installed SDK ante handler with real signed
SDK bank-send transactions and production HJC account/restricted-bank keepers.
It covers valid ante acceptance, tampered signature, unrelated signing key,
future sequence, wrong chain ID, insufficient fee balance, replayed sequence,
and signature-verification gas exhaustion. Rejection tests discard the
ante-handler cache context and assert no sender balance or sequence mutation.

CI run [#603](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53335921982)
passed all workflow steps on commit
`3f93339e794a616cb1e3340bb43b3f54847653a1`, including these tests, full
package tests, race tests, vet, build, validator recovery, and four-validator
integration. Commit `58ac514b7a8239a2f7d3f9816fb1550508908c55` then
corrected the future-sequence test name/diagnostic; CI run
[#604](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53336760306)
was still in progress when this update was prepared.

**Important limitation:** the new tests invoke the installed ante handler
directly under a cache context. They are not full BaseApp
`CheckTx`/`FinalizeBlock` integration tests and do not exercise message
execution/recipient balance changes, commit, or restart replay. Public-key
address mismatch, malformed/missing signature counts, wrong account number,
invalid fee denomination/minimum-fee policy, and feegrant cases are also not
covered by this suite. Those findings remain **REVIEW / NOT VERIFIED**.
The full BaseApp pipeline acceptance gate remains open.

Accordingly, update the transaction authorization disposition to:
**ANTE-HANDLER REGRESSION SUITE: PASS for the cases listed above on the
CI-verified commit; FULL BASEAPP TRANSACTION PIPELINE: REVIEW / NOT VERIFIED.**
This does not close validator key custody, production peer/API hardening, or
independent security review. Overall Stage 5 remains **IN PROGRESS**; PR #4
must remain draft and unmerged.

# Stage 5 Security Audit — Interim Review

Date: 2027-01-02
Branch: `stage5/encrypted-wallet-remediation`
Pull request: #4 — Stage 5 encrypted legacy wallet storage and prototype isolation

## Scope and evidence

This is a source-level interim review, not a production security certification. GitHub Actions run `53326354068` (workflow run #565) completed successfully for commit `81ce7dbb9a3dda433a183332bcf677fc161a64b4`. All 15 workflow steps passed, including formatting, committed dependency/IAVL checks, validator genesis/startup/restart recovery, the four-validator integration harness, full HJC package tests, race tests, `go vet`, and build. This run also verifies the newly added wallet write/close/rename/directory-sync failure-injection tests.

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

## Open security work — not passed

1. **Password strength and lifecycle:** A 12-byte minimum is only a length check, not an entropy guarantee. Document a high-entropy passphrase policy, secure offline backup/recovery and rotation, and never log or persist passwords. Converting `[]byte` to `string` creates an immutable password copy that cannot be explicitly zeroed.
2. **Write-failure safety:** Deterministic write, close, rename, and directory-sync failure-injection tests have now been added. They assert that write, close, and rename failures preserve the previous wallet, while a directory-sync failure returns an error after the replacement is already visible. These tests are pending CI execution; do not count them as passed until the new run completes.
3. **Production validator key custody:** This encrypted legacy wallet is not the CometBFT validator signing-key lifecycle. Audit keyring backend selection, file permissions, backups, key rotation, remote signer/HSM options, and operational recovery separately.
4. **Peer and transport security:** Audit peer authentication, secure transport configuration, firewall policy, and validator admission controls separately.
5. **Application-level security:** Source inspection confirms the production core-keeper constructor wraps the bank keeper with `EnforceHJCSupplyCap`, and the same restricted bank keeper is passed to staking, mint, distribution, governance, and other bank-using modules. The mint keeper is configured with `HJCNoAutomaticMintFn`. A production-constructor integration test verifies minting exactly to the cap succeeds and minting above it is rejected without changing supply. Genesis validation code checks bank supply, staking denomination, mint denomination, and mint maximum; however, the complete genesis-validation invocation path, transaction ante/authorization/replay protections, and all state-recovery failure modes still require end-to-end verification. Do not infer these controls from the disabled legacy prototype.

## Interim disposition

- Encrypted legacy wallet source and existing CI coverage: **PASS for the inspected PR head; independent security review still required**.
- Legacy executable isolation: **PASS for source/CI checks**.
- Committed dependency checksum baseline and reproducibility enforcement: **PASS in CI run #565**.
- Password/recovery operational guidance: **DOCUMENTED; code-level password-memory limitation remains REVIEW**.
- Deterministic write/close/rename/directory-sync failure tests: **PASS in CI run #565**.
- Production validator key management: **REVIEW**.
- Peer/network security: **REVIEW**.
- Cosmos SDK supply-cap wiring: **SOURCE REVIEW PASS + integration test PASS**; complete genesis-validation invocation, ante/authorization/replay, and recovery review: **REVIEW**.
- Overall Stage 5: **NOT YET VERIFIED**.

Keep PR #4 in draft and do not describe HJC as production-ready. Complete the remaining reviews before Stage 5 acceptance. CI run #565 has verified the tightened dependency check and wallet failure-injection tests, but CI success alone does not establish production security.

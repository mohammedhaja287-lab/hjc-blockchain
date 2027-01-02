# Stage 5 Security Audit — Interim Review

Date: 2027-01-02
Branch: `stage5/encrypted-wallet-remediation`
Pull request: #4 — Stage 5 encrypted legacy wallet storage and prototype isolation

## Scope and evidence

This is a source-level interim review, not a production security certification. CI run 53313134884 completed successfully for PR head `ce60eac82f724f20c85a87dd4bcbe6f656e07e4a`. Its job passed formatting, IAVL recovery tests, module verification, validator startup/restart smoke tests, four-validator integration, full tests, race tests, vet, and build.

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

1. **Dependency reproducibility:** `hjc-chain/go.sum` is absent from the branch (GitHub returns 404). CI currently generates `go.mod` and `go.sum` during `go mod tidy` and uploads them as an artifact; this proves dependency resolution but does not establish a committed checksum baseline. Commit the exact generated manifests, then make CI require them and fail if `go mod tidy` changes either file.
2. **Password strength and lifecycle:** A 12-byte minimum is only a length check, not an entropy guarantee. Document a high-entropy passphrase policy, secure offline backup/recovery and rotation, and never log or persist passwords. Converting `[]byte` to `string` creates an immutable password copy that cannot be explicitly zeroed.
3. **Write-failure safety:** Add deterministic write, close, rename, and directory-sync failure injection. Verify failures before rename preserve the previous wallet. A directory-sync error occurs after rename, so callers must understand that the replacement may already be visible even though SaveWallet returns an error.
4. **Production validator key custody:** This encrypted legacy wallet is not the CometBFT validator signing-key lifecycle. Audit keyring backend selection, file permissions, backups, key rotation, remote signer/HSM options, and operational recovery separately.
5. **Peer and transport security:** Audit peer authentication, secure transport configuration, firewall policy, and validator admission controls separately.
6. **Application-level security:** Independently verify consensus-enforced maximum supply, transaction authorization/ante handling, replay protection, and state persistence/recovery on the Cosmos SDK application path. Do not use the disabled legacy prototype as evidence for these controls.

## Interim disposition

- Encrypted legacy wallet source and CI: **PASS for the inspected PR head; independent security review still required**.
- Legacy executable isolation: **PASS for source/CI checks**.
- Dependency checksum baseline: **FAIL / missing from branch**.
- Password lifecycle and deterministic write-failure tests: **REVIEW**.
- Production validator key management: **REVIEW**.
- Peer/network security: **REVIEW**.
- Overall Stage 5: **NOT YET VERIFIED**.

Keep PR #4 in draft and do not describe HJC as production-ready. Complete the dependency baseline and remaining reviews before Stage 5 acceptance.

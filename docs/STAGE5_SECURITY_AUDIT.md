# Stage 5 Security Audit — Interim Review

Date: 2027-01-02
Branch: `stage5/encrypted-wallet-remediation`
Pull request: #4 — Stage 5 encrypted legacy wallet storage and prototype isolation

## Scope and evidence

This is a source-level interim review of the Stage 5 branch. It is not a production security certification. No local test execution is claimed in this report. CI results must be checked against the current PR head before any test item is marked passed.

Files inspected:
- `hjc-chain/wallet.go`
- `hjc-chain/wallet_test.go`
- `hjc-chain/main.go`
- `hjc-chain/LEGACY_PROTOTYPE_SECURITY.md`
- `.github/workflows/hjc-app-tests.yml`

## Observed safeguards

- Wallet private-key JSON is encrypted with AES-256-GCM.
- Key derivation uses PBKDF2-HMAC-SHA256 with a random 16-byte salt and 600,000 iterations.
- GCM uses a fresh random nonce and fixed version-specific additional authenticated data.
- Wallet writes use a same-directory temporary file, mode 0600, file sync, atomic rename, and containing-directory sync.
- Loading uses a 1 MiB bounded read and checks envelope version, salt and nonce lengths, authentication, key-pair consistency, and address derivation.
- The loader rejects legacy plaintext wallet JSON.
- Tests cover round-trip, wrong password, tampering, file permissions, short passwords, plaintext rejection, malformed envelopes, oversized files, replacement of an existing wallet, and message signatures.
- The root-level legacy executable's `main` exits with a warning and directs operators to `./cmd/hjcd`.
- The CI workflow includes `go test -race -count=1 ./...`, `go vet ./...`, and `go build ./...`.

## Open security work — not passed

1. **Production validator key custody:** The encrypted legacy wallet is not the CometBFT validator signing-key lifecycle. Audit keyring backend selection, file permissions, backups, key rotation, remote signer/HSM options, and operational recovery separately.
2. **Peer and transport security:** This change does not establish peer authentication, secure transport configuration, firewall policy, or validator admission controls.
3. **Dependency reproducibility:** The branch has no committed `hjc-chain/go.sum` at the inspected ref. CI is being used to generate and verify the dependency checksums; the generated file must still be committed and the workflow must then require it and detect any unexpected module metadata changes.
4. **Password strength and lifecycle:** A 12-byte minimum is only a length check, not an entropy guarantee. Document a high-entropy passphrase policy, avoid logging or persisting passwords, and define secure recovery/rotation procedures.
5. **Durability and filesystem assumptions:** The file is synced before rename, but the containing directory is not synced after rename. Review crash-durability requirements and platform/filesystem behavior before relying on this file format for critical custody.
6. **Negative-path coverage:** Unsupported versions, malformed salt/nonce/ciphertext, oversized input, and existing-file replacement now have tests. Add deterministic write/rename-failure injection and prove the previous wallet remains intact on failure.
7. **Application-level security:** Separately verify consensus-enforced maximum supply, transaction authorization/ante handling, replay protection, and state persistence/recovery on the Cosmos SDK application path. The root legacy prototype is not evidence for these controls.

## Interim disposition

- Encrypted legacy wallet implementation: **source-level safeguards observed; CI verification pending**.
- Legacy executable isolation: **source-level safeguard observed; CI verification pending**.
- Production validator key management: **REVIEW**.
- Peer/network security: **REVIEW**.
- Dependency checksum baseline: **REVIEW**.
- Overall Stage 5: **NOT YET VERIFIED** (latest CI pending).

Do not merge PR #4 or describe HJC as production-ready based on this interim review. Re-run and inspect CI on the latest PR head, address the open items, and obtain an independent security review before production use.

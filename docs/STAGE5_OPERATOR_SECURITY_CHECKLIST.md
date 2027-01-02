# Stage 5 Operator Security Evidence Checklist

Status: REQUIRED BEFORE STAGE 5 ACCEPTANCE

This checklist closes the deployment-only findings that cannot be proven by source review or GitHub Actions. Do not place private keys, seeds, passwords, signer tokens, or unredacted secret configuration in this repository, pull request comments, CI artifacts, or chat.

## 1. Validator signing-key custody

For every validator deployment, collect a redacted evidence bundle containing:

- CometBFT and HJC binary versions and the validator's deployment role.
- Confirmation that the service runs as a dedicated non-root OS account.
- Ownership and restrictive permissions for the node home, `config/priv_validator_key.json`, and `data/priv_validator_state.json`. The private-validator key and last-sign state are separate critical assets.
- Confirmation that only one live signer can use a validator identity at a time.
- Documented key generation, access approval, rotation, compromise, validator replacement, and decommissioning procedures.
- Encrypted offline backup policy for the validator key, last-sign state, node identity, and required chain data. Keep backup decryption material separately controlled.
- A restore drill performed on an isolated, non-signing environment. Verify the last-sign state and chain identity without activating a second signer.
- If a remote signer/HSM is selected, record the supported implementation, endpoint isolation, authentication, availability, backup, and recovery tests.

Never reset or roll back CometBFT last-sign state as routine recovery. Never restore one validator identity onto a second active signer.

Useful read-only checks on the operator host (adapt paths and OS tools):
```sh
id
stat -c '%U:%G %a %n' "$HJC_HOME" "$HJC_HOME/config/priv_validator_key.json" "$HJC_HOME/data/priv_validator_state.json"
```
Do not paste private-key file contents into evidence.

## 2. Peer, RPC, and API exposure

For each validator, full node, and public query node, collect redacted `config.toml` and `app.toml` plus firewall/security-group evidence. Confirm:

- P2P is reachable only from intended peers/networks and peer admission/connection policy is documented.
- CometBFT RPC, REST, gRPC, gRPC-Web, profiling, and signer interfaces are private by default.
- Any intentionally public query interface is behind a reviewed gateway with TLS, authentication where appropriate, rate limiting, request limits, and an explicit query gas limit.
- CORS is not treated as authentication.
- Unsafe RPC methods, Swagger, profiling, and administrative interfaces are disabled unless specifically required and separately protected.
- Firewall rules expose only required ports; validator and signer management interfaces are not public.
- The four-node local test settings (P2P on 0.0.0.0 and duplicate local IP allowance) are not copied blindly into production.

Evidence must show effective deployed listener addresses and firewall policy, not just a sample configuration template.

## 3. SDK transaction authorization

Before closing the application-level finding, run and record tests against the actual HJC Cosmos SDK transaction pipeline for:

- A valid signed transaction: expected state change, fee deduction, and sequence increment.
- Tampered signature, wrong signer/public key, and malformed sign document: rejected with no unintended state mutation.
- Stale/replayed and future sequence: rejected as expected; no duplicate transfer.
- Insufficient fee and invalid fee denomination.
- Feegrant: valid allowance, unauthorized granter, exhausted allowance, expired/revoked allowance.
- Signature gas exhaustion and malformed/expensive signature handling.
- Duplicate delivery across CheckTx, FinalizeBlock, and restart/replay.

The current ante-handler wiring assertion and non-signable transaction-type rejection test are useful regression coverage, but do not replace these cases. Legacy prototype signed-transaction tests are not evidence for the SDK pipeline.

## 4. Recovery, persistence, and release evidence

- Preserve the successful Stage 4 four-validator and clean-node snapshot/state-sync recovery evidence.
- Separately document production database backup cadence, encryption, retention, access control, restore ownership, and tested recovery point/time objectives.
- Test restore on an isolated environment using the exact pinned HJC/SDK/CometBFT versions.
- Verify chain ID, height, app hash, supply invariant, validator identity, and last-sign state before any restored node is allowed to sign or join production.
- Record software provenance, pinned dependency verification, CI run URLs, and an independent security review disposition.

## Acceptance rule

Stage 5 may be marked complete only when:

1. Current-branch formatting, dependency reproducibility, all-package tests, race tests, vet, build, validator smoke tests, and four-validator integration all pass.
2. SDK transaction authorization negative-path tests pass.
3. Validator custody and network/API deployment evidence is reviewed and accepted.
4. Recovery procedures are tested and an independent security review has no unresolved critical/high findings.

Until then, report Stage 5 as **IN PROGRESS — CODE REMEDIATION PARTLY VERIFIED; DEPLOYMENT EVIDENCE / ADVERSARIAL TESTS OPEN**. Passing CI is not production security certification.

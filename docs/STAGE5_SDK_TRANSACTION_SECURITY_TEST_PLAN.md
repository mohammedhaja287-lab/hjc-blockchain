# Cosmos SDK transaction security test plan

Date: 2027-01-02  
Target: Stage 5 branch `stage5/encrypted-wallet-remediation`  
Pinned stack: Cosmos SDK `v0.55.2`, CometBFT `v0.40.1`

## Purpose

Turn the current ante-handler wiring check and narrow non-signable-transaction negative test into an application-level security test suite. The suite must exercise the actual HJC BaseApp ante handler and real SDK transaction encoding/signing path. Do not substitute legacy prototype transaction tests or isolated decorator-only tests for full application-pipeline evidence.

## Verified baseline

- HJC constructs and installs the standard SDK ante handler.
- `TestNewHJCAppConstructsCompleteApplication` asserts the handler is non-nil.
- `TestHJCSetPubKeyAnteDecoratorRejectsNonSignableTransactionType` invokes the SDK SetPubKey decorator and rejects a transaction without `authsigning.SigVerifiableTx`.
- The latest recorded full code CI run is #600 on `faef356`, with formatting, dependency checks, validator recovery, four-validator integration, all package tests, race tests, vet, and build successful.
- The subsequent documentation-only checkpoint commit does not itself establish a new code-test result.

## Harness requirements

1. Construct an isolated HJC app with a fresh in-memory database and temporary home.
2. Initialize a valid HJC genesis state, including the configured HJC bank denomination, supply cap, staking bond denomination, and required module genesis.
3. Use the application's actual `TxConfig` and protobuf transaction encoder; create a funded signer account through genesis or keeper setup, preserving account number and sequence.
4. Build and sign a real bank-send SDK transaction with the chain ID and correct account number/sequence. Submit through the app's actual transaction path, not by calling a single ante decorator directly.
5. Use isolated app/database state per test case. Assert balances, account sequence, and committed state before and after each rejected transaction.
6. Record whether each assertion exercises CheckTx, Deliver/FinalizeBlock, or both. Do not conflate mempool rejection with committed-state behavior.

## Required test cases

| Case | Expected result | Required state assertion |
|---|---|---|
| Valid signed HJC bank send | Accept and commit | Recipient balance increases; signer sequence advances once; fee charged as configured |
| Signature byte tampered after signing | Reject | No committed transfer or sequence advance |
| Signature made by a different key | Reject | No committed transfer or sequence advance |
| Public key does not derive to signer address | Reject | No committed transfer or sequence advance |
| Missing signature / wrong signature count | Reject | No committed transfer or sequence advance |
| Stale/replayed sequence | Reject | No second transfer; sequence unchanged after rejection |
| Future sequence | Reject | No transfer; sequence unchanged |
| Wrong account number or chain ID | Reject | No transfer; sequence unchanged |
| Insufficient fee balance | Reject | No transfer; no unexpected sequence mutation |
| Invalid fee denomination / below minimum fee | Reject according to configured fee policy | No transfer; no unexpected mutation |
| Signature gas exhaustion | Reject safely | No committed transfer |
| Duplicate transaction delivery | Reject or remain idempotent per SDK execution semantics | Exactly one committed transfer |
| Restart then replay prior transaction | Reject replay | No second committed transfer |

Feegrant allowance authorization, exhaustion, revocation, and expiry should be separate cases if HJC enables feegrant in its production module configuration. If the module is disabled or unavailable in the tested app, document that fact rather than claiming feegrant coverage.

## SDK version-specific implementation guidance

The matching Cosmos SDK v0.55.2 ante source defines `SetPubKeyDecorator` and `SigVerificationDecorator` contracts around `authsigning.SigVerifiableTx`; `SetPubKeyDecorator` rejects a transaction that does not implement this interface. The SDK's own `x/auth/ante/ante_test.go` uses real private keys, test accounts, signed transactions, account numbers, sequences, and explicit expected error cases. Follow those patterns while using HJC's real app keepers and configured sign mode.

Do not copy a test helper from a different SDK release. Pin all test helper/API usage to v0.55.2 and keep the HJC app's own genesis and keeper invariants intact.

## Acceptance gate

- Every case has a named test and deterministic expected result.
- Negative cases prove no unintended committed state mutation.
- At least the valid transfer, tampered signature, wrong signer, stale sequence, and insufficient fee cases run through the full HJC app transaction pipeline.
- Run targeted tests, `go test ./...`, `go test -race ./...`, `go vet ./...`, and build in CI on the exact resulting branch head.
- Audit document records exact commit and workflow run before changing any finding to PASS.

## Current status

**PLAN DEFINED — IMPLEMENTATION NOT YET VERIFIED.** The existing narrow decorator test is not counted as satisfying these acceptance cases. Production validator-key custody, production network/API configuration, and independent security review remain separate operational gates.


## Implementation progress — 2027-01-02

The first real signed-transaction ante regression suite is now implemented in
`hjc-chain/app/transaction_ante_security_test.go`. It constructs the actual
HJC application with an in-memory database, uses the production-installed
`AnteHandler`, production account and restricted bank keepers, the HJC
`TxConfig`, a real SDK direct-sign-mode bank-send transaction, and real
secp256k1 signatures.

Named tests currently cover:

- valid signed transaction ante acceptance, sequence increment, and fee
  deduction;
- tampered signature rejection;
- transaction signed by a key unrelated to the sender rejection;
- future sequence rejection (the test was explicitly renamed to avoid
  incorrectly calling sequence 1 against expected sequence 0 "stale");
- wrong chain ID rejection;
- insufficient fee balance rejection;
- replay of an already accepted sequence rejection; and
- signature-verification gas exhaustion rejection.

For rejected cases, the helper runs the production ante handler in a cache
context and discards the cache on error; tests assert that sender balance and
sequence remain unchanged. This is evidence for the installed ante chain and
its state-cache behavior in this test harness.

CI run [#603](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53335921982)
completed successfully on commit
`3f93339e794a616cb1e3340bb43b3f54847653a1`, including all-package tests,
race tests, vet, build, validator recovery, and four-validator integration.
A follow-up naming-only correction was committed as
`58ac514b7a8239a2f7d3f9816fb1550508908c55`; its CI run
[#604](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53336760306)
was still in progress at the time this note was written.

**Scope limitation:** these tests call the installed ante handler directly.
They do not submit encoded transactions through BaseApp `CheckTx`,
`FinalizeBlock`, `Commit`, or restart/replay processing. They do not yet
assert recipient balance changes from message execution. Therefore the full
application-pipeline acceptance gate above remains **NOT COMPLETE**. Missing
cases include explicit public-key/address mismatch, missing/wrong signature
count, wrong account number, invalid fee denomination/minimum-fee policy,
feegrant behavior (if enabled), and full CheckTx/FinalizeBlock duplicate and
restart replay behavior. Do not label the current suite "full BaseApp
transaction integration".

Production validator-key custody, deployment listener/API hardening, and
independent security review remain separate operational gates.

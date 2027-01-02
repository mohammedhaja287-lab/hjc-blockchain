# Stage 5 CI checkpoint — 2027-01-02

Branch: `stage5/encrypted-wallet-remediation`  
Pull request: [#4](https://github.com/mohammedhaja287-lab/hjc-blockchain/pull/4)  
Current PR head at checkpoint: `faef3567edb80e30a59233cecd6425ef601e0d05`

## Verified CI evidence

The latest two completed workflow runs on the Stage 5 branch both succeeded:

| Run | Commit | Result |
|---|---|---|
| [#600](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53332327118) | `faef356` (current PR head) | **PASS** |
| [#599](https://github.com/mohammedhaja287-lab/hjc-blockchain/actions/runs/53331854099) | `305497d` | **PASS** |

Run #600's completed job reports success for all executed steps: Go formatting; committed dependency/IAVL recovery and checksum verification; validator genesis, daemon startup and restart recovery; four-validator Stage 4 integration; evidence uploads; all HJC package tests; race tests; `go vet`; and build.

Run #599 also completed successfully on its earlier commit. Run #600 is the authoritative CI result for the current PR head recorded above.

## What this establishes

- The Stage 5 branch at `faef356` passes the repository's complete configured Go verification workflow.
- The configured single-validator restart-recovery and four-validator integration harnesses pass in CI.
- The current source includes an assertion that the constructed HJC application has a non-nil SDK ante handler.
- The current source includes a narrow negative test, `TestHJCSetPubKeyAnteDecoratorRejectsNonSignableTransactionType`, proving that the SDK SetPubKey decorator rejects a transaction lacking the SDK signature-verifiable interface.

## What this does not establish

CI success is not a production security certification. The non-signable-transaction test is not a forged-signature test and does not establish signer mismatch, sequence/replay rejection, fee insufficiency, feegrant policy, signature-gas exhaustion, or full CheckTx/FinalizeBlock replay behavior.

Production validator key custody, signing-state backup and restore, single-active-signer enforcement, remote signer/HSM deployment, peer admission, production listener exposure, TLS/authentication, firewall policy, and independent security review remain **REVIEW / NOT VERIFIED**. No production secrets should be committed or uploaded as CI artifacts.

## Disposition

Stage 5 remains **IN PROGRESS — NOT YET VERIFIED**. Keep PR #4 draft and unmerged. Do not describe HJC as production-ready. The next code-level priority is a proper SDK transaction test harness for signed transaction acceptance and adversarial signature/signer/sequence/fee rejection paths; production operational findings require deployment-specific evidence that cannot be fabricated by repository-only changes.

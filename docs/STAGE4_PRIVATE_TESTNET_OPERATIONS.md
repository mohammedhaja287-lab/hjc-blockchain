# HJC Private Testnet Operations Runbook

Status: **DRAFT — Stage 4 private-testnet procedures; selected recovery/discovery checks verified; not production operations guidance**

## Scope and safety boundary

This runbook applies only to the isolated local/private testnet using chain ID `hjc-testnet-1`. It does not authorize public RPC exposure, production validator operation, production key generation, or production backup handling.

## Network access

- Keep CometBFT RPC, gRPC, pprof, and administrative endpoints bound to loopback or a private network protected by firewall and access controls.
- Do not publish RPC endpoints or open P2P ports to the public internet for this local testnet.
- Disable unused API and gRPC-Web listeners.
- Use unique ports and home directories per validator.
- `allow_duplicate_ip=true` is a local same-host test-mesh exception only. Do not copy it to a public deployment.

## Validator key custody

- Generate fresh, test-only validator and node keys for each testnet run.
- Never copy production keys into testnet homes or commit key files, keyring files, mnemonics, private-validator state, or generated genesis containing sensitive test material.
- Restrict home-directory permissions to the operating-system account running that validator.
- Treat keyring test-backend files as disposable test secrets; do not use the test backend for production.
- For a production network, require a separately reviewed signing-key custody design, hardware-backed or remote signing where appropriate, access separation, and tested key-recovery procedures.

## Backups and restoration

- Stop a validator cleanly before making a filesystem-level copy of its database directory. Copying a live LevelDB/IAVL database is not an atomic backup procedure.
- Record chain ID, node identity, backup timestamp, last committed height, and AppHash alongside each backup.
- Create an archive and cryptographic checksum; store the archive separately from the source home.
- Restore into the same validator identity and compatible software version. Do not reuse a validator's private-validator state on a second simultaneously running node.
- Start the restored validator in isolation/private networking, allow it to catch up, and compare its AppHash at the recorded backup height with the pre-backup value.
- Keep at least one independent copy until restore verification succeeds.
- This Stage 4 harness tests cold data-directory archive/restore. It is not yet a tested off-site, encrypted, automated backup service.

## Monitoring

For each validator, record:
- chain ID, node ID, latest height, latest block time, and AppHash;
- peer count and peer reconnection events;
- process restarts, disk availability, and database errors;
- RPC/gRPC availability from authorized private clients;
- transaction inclusion latency and block interval;
- total `uhjc` supply and whether it remains at or below 21,000,000,000,000.

Alert on stalled height, repeated peer loss, AppHash divergence, unexpected supply changes, disk exhaustion, or repeated process restarts. Avoid logging private keys, keyring contents, mnemonics, or authorization tokens.

## Incident response

1. Preserve logs and record chain ID, node ID, height, AppHash, and UTC time.
2. Do not delete or overwrite validator data before taking a forensic copy.
3. Isolate a misbehaving node from peers if it is causing instability; preserve its home and logs.
4. Compare its height and AppHash with healthy nodes at a common height.
5. Restore only from a verified backup and never run two copies with the same validator signing identity concurrently.
6. If a suspected key compromise occurs, stop signing with that key and follow a separately approved validator key-rotation/recovery plan. Do not improvise key rotation on a live network.
7. Document the root cause, corrective action, and retest evidence before returning the node to service.

## Stage 4 limitations

- The current automated testnet validates a four-validator local persistent-peer mesh and validator restart/rejoin.
- Same-validator cold backup/restore and independent non-validator cold recovery passed CI run 53296866882. The independent restore retained a newly generated node/consensus identity and verified AppHash, recipient balance, supply, and catch-up.
- Fresh non-validator CometBFT state-sync/snapshot bootstrap passed CI run 53296866882; the harness requires the explicit "Snapshot restored" event, a height above the trust height, catching_up=false, and a matching AppHash.
- Dedicated seed discovery passed CI run 53296866882: a fresh observer using only the seed address discovered 6 peers, synced to height 27, and matched the source AppHash. The three-batch load sample also passed: 15 transactions committed across heights 9–24 in 76,588 ms, with four-validator convergence. This bounded sample is not a sustained capacity benchmark.
- The earlier five-transaction sample took 24,279 ms; the later 15-transaction sample took 76,588 ms. Neither is a sustained capacity benchmark and no throughput/SLA claim should be inferred.
- Existing upgrade-handler unit/integration tests validate guarded migration behavior, but no two-binary software-upgrade rehearsal has yet been performed. The repository currently has no released/tagged pair of distinct HJC application binaries; identical binaries must not be presented as an upgrade rehearsal. The testnet must not be declared upgrade-rehearsal complete until an old binary and a new binary are run against the same test-only chain state.
- This document is operational guidance for a private test environment, not an independent security audit or production runbook.

# Legacy HJC prototype is disabled

The files in the module root (including the historical in-memory transaction demo)
are retained for compatibility and regression testing only. They are **not** the
HJC blockchain node, do not implement Cosmos SDK consensus, and must not be used
for validator operations, wallet custody, production transactions, or launch.

The root executable intentionally exits with a warning. Use the Cosmos SDK daemon:

```sh
go run ./cmd/hjcd --help
```

For a production build, compile `./cmd/hjcd` and follow the deployment and
validator-key management runbooks. Validator signing keys are managed by the
Cosmos SDK/CometBFT keyring and node configuration, not by the legacy
`Wallet` JSON file format.

## Legacy wallet files

The root-package wallet file API now requires a password and stores private keys
using AES-256-GCM authenticated encryption. Key derivation uses PBKDF2-HMAC-SHA256
with a random 16-byte salt and 600,000 iterations. Files are written atomically
with mode 0600. Old plaintext wallet JSON files are intentionally not accepted
by the encrypted loader.

Before upgrading any legacy wallet data, make a secure offline backup. Do not
delete the original until a separately verified migration procedure exists.
Never reuse a production validator signing key in this legacy wallet format.

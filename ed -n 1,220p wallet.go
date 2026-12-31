[1mdiff --git a/hjc-chain/wallet.go b/hjc-chain/wallet.go[m
[1mindex 9bda553..62cade1 100644[m
[1m--- a/hjc-chain/wallet.go[m
[1m+++ b/hjc-chain/wallet.go[m
[36m@@ -5,9 +5,9 @@[m [mimport ([m
 	"crypto/aes"[m
 	"crypto/cipher"[m
 	"crypto/ed25519"[m
[32m+[m	[32m"crypto/pbkdf2"[m
 	"crypto/rand"[m
 	"crypto/sha256"[m
[31m-	"crypto/pbkdf2"[m
 	"encoding/hex"[m
 	"encoding/json"[m
 	"errors"[m
[36m@@ -18,8 +18,8 @@[m [mimport ([m
 )[m
 [m
 const ([m
[31m-	walletFileVersion = 1[m
[31m-	walletSaltSize = 16[m
[32m+[m	[32mwalletFileVersion      = 1[m
[32m+[m	[32mwalletSaltSize         = 16[m
 	walletPBKDF2Iterations = 600000[m
 )[m
 [m
[36m@@ -67,7 +67,7 @@[m [mfunc SaveWallet(path string, wallet Wallet, password []byte) error {[m
 		return fmt.Errorf("generate wallet salt: %w", err)[m
 	}[m
 [m
[31m-	key, err := pbkdf2.Key(password, salt, walletPBKDF2Iterations, 32, sha256.New)[m
[32m+[m	[32mkey, err := pbkdf2.Key(sha256.New, string(password), salt, walletPBKDF2Iterations, 32)[m
 	if err != nil {[m
 		return fmt.Errorf("derive wallet encryption key: %w", err)[m
 	}[m
[36m@@ -94,9 +94,9 @@[m [mfunc SaveWallet(path string, wallet Wallet, password []byte) error {[m
 	defer zeroBytes(plain)[m
 [m
 	envelope := encryptedWalletFile{[m
[31m-		Version: walletFileVersion,[m
[31m-		Salt: salt,[m
[31m-		Nonce: nonce,[m
[32m+[m		[32mVersion:    walletFileVersion,[m
[32m+[m		[32mSalt:       salt,[m
[32m+[m		[32mNonce:      nonce,[m
 		Ciphertext: gcm.Seal(nil, nonce, plain, walletFileAAD),[m
 	}[m
 	encoded, err := json.Marshal(envelope)[m
[36m@@ -157,7 +157,7 @@[m [mfunc LoadWallet(path string, password []byte) (Wallet, error) {[m
 		return wallet, fmt.Errorf("invalid wallet salt")[m
 	}[m
 [m
[31m-	key, err := pbkdf2.Key(password, envelope.Salt, walletPBKDF2Iterations, 32, sha256.New)[m
[32m+[m	[32mkey, err := pbkdf2.Key(sha256.New, string(password), envelope.Salt, walletPBKDF2Iterations, 32)[m
 	if err != nil {[m
 		return wallet, fmt.Errorf("derive wallet encryption key: %w", err)[m
 	}[m

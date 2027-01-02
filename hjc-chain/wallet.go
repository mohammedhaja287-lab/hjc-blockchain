package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ed25519"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const (
	walletFileVersion      = 1
	walletSaltSize         = 16
	walletPBKDF2Iterations = 600000
	maxWalletFileSize      = 1 << 20
)

var walletFileAAD = []byte("HJC encrypted wallet file v1")

type Wallet struct {
	Address    string
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
}

type encryptedWalletFile struct {
	Version    int    `json:"version"`
	Salt       []byte `json:"salt"`
	Nonce      []byte `json:"nonce"`
	Ciphertext []byte `json:"ciphertext"`
}

func GenerateWallet() (Wallet, error) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Wallet{}, err
	}
	hash := sha256.Sum256(publicKey)
	return Wallet{
		Address:    hex.EncodeToString(hash[:20]),
		PublicKey:  publicKey,
		PrivateKey: privateKey,
	}, nil
}

type walletTempFile interface {
	Chmod(os.FileMode) error
	Write([]byte) (int, error)
	Sync() error
	Close() error
	Name() string
}

type walletDirectory interface {
	Sync() error
	Close() error
}

type walletFileOps struct {
	createTemp func(string, string) (walletTempFile, error)
	rename     func(string, string) error
	openDir    func(string) (walletDirectory, error)
}

func systemWalletFileOps() walletFileOps {
	return walletFileOps{
		createTemp: func(dir, pattern string) (walletTempFile, error) {
			return os.CreateTemp(dir, pattern)
		},
		rename: os.Rename,
		openDir: func(path string) (walletDirectory, error) {
			return os.Open(path)
		},
	}
}

// SaveWallet encrypts the wallet with a password before writing it to disk.
// Passwords must contain at least 12 bytes. The file is written with mode 0600.
func SaveWallet(path string, wallet Wallet, password []byte) error {
	return saveWalletWithFileOps(path, wallet, password, systemWalletFileOps())
}

func saveWalletWithFileOps(path string, wallet Wallet, password []byte, ops walletFileOps) error {
	if !VerifyWallet(wallet) {
		return fmt.Errorf("invalid wallet")
	}
	if len(password) < 12 {
		return fmt.Errorf("wallet password must contain at least 12 bytes")
	}

	salt := make([]byte, walletSaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return fmt.Errorf("generate wallet salt: %w", err)
	}
	key, err := pbkdf2.Key(sha256.New, string(password), salt, walletPBKDF2Iterations, 32)
	if err != nil {
		return fmt.Errorf("derive wallet encryption key: %w", err)
	}
	defer zeroBytes(key)

	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("create wallet cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("create wallet authenticator: %w", err)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return fmt.Errorf("generate wallet nonce: %w", err)
	}

	plain, err := json.Marshal(wallet)
	if err != nil {
		return fmt.Errorf("encode wallet: %w", err)
	}
	defer zeroBytes(plain)

	envelope := encryptedWalletFile{
		Version:    walletFileVersion,
		Salt:       salt,
		Nonce:      nonce,
		Ciphertext: gcm.Seal(nil, nonce, plain, walletFileAAD),
	}
	encoded, err := json.Marshal(envelope)
	if err != nil {
		return fmt.Errorf("encode encrypted wallet: %w", err)
	}

	tmp, err := ops.createTemp(filepath.Dir(path), ".hjc-wallet-*.tmp")
	if err != nil {
		return fmt.Errorf("create temporary wallet file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("secure temporary wallet file: %w", err)
	}
	if _, err := tmp.Write(encoded); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write encrypted wallet: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync encrypted wallet: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close encrypted wallet: %w", err)
	}
	if err := ops.rename(tmpName, path); err != nil {
		return fmt.Errorf("replace wallet file: %w", err)
	}
	// Persist the directory entry update where the filesystem supports directory sync.
	dir, err := ops.openDir(filepath.Dir(path))
	if err != nil {
		return fmt.Errorf("open wallet directory for sync: %w", err)
	}
	defer dir.Close()
	if err := dir.Sync(); err != nil {
		return fmt.Errorf("sync wallet directory: %w", err)
	}
	return nil
}

// LoadWallet decrypts a wallet file and verifies its key pair and address.
func LoadWallet(path string, password []byte) (Wallet, error) {
	var wallet Wallet
	if len(password) < 12 {
		return wallet, fmt.Errorf("wallet password must contain at least 12 bytes")
	}
	file, err := os.Open(path)
	if err != nil {
		return wallet, err
	}
	defer file.Close()
	encoded, err := io.ReadAll(io.LimitReader(file, maxWalletFileSize+1))
	if err != nil {
		return wallet, fmt.Errorf("read encrypted wallet: %w", err)
	}
	if len(encoded) > maxWalletFileSize {
		return wallet, fmt.Errorf("encrypted wallet file exceeds %d bytes", maxWalletFileSize)
	}
	var envelope encryptedWalletFile
	if err := json.Unmarshal(encoded, &envelope); err != nil {
		return wallet, fmt.Errorf("invalid encrypted wallet file: %w", err)
	}
	if envelope.Version != walletFileVersion {
		return wallet, fmt.Errorf("unsupported wallet file version")
	}
	if len(envelope.Salt) != walletSaltSize {
		return wallet, fmt.Errorf("invalid wallet salt")
	}
	key, err := pbkdf2.Key(sha256.New, string(password), envelope.Salt, walletPBKDF2Iterations, 32)
	if err != nil {
		return wallet, fmt.Errorf("derive wallet encryption key: %w", err)
	}
	defer zeroBytes(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return wallet, fmt.Errorf("create wallet cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return wallet, fmt.Errorf("create wallet authenticator: %w", err)
	}
	if len(envelope.Nonce) != gcm.NonceSize() {
		return wallet, fmt.Errorf("invalid wallet nonce")
	}
	plain, err := gcm.Open(nil, envelope.Nonce, envelope.Ciphertext, walletFileAAD)
	if err != nil {
		return wallet, errors.New("wallet decryption failed: incorrect password or damaged file")
	}
	defer zeroBytes(plain)
	if err := json.Unmarshal(plain, &wallet); err != nil {
		return Wallet{}, fmt.Errorf("invalid decrypted wallet: %w", err)
	}
	if !VerifyWallet(wallet) {
		return Wallet{}, fmt.Errorf("wallet verification failed")
	}
	return wallet, nil
}

func zeroBytes(value []byte) {
	for i := range value {
		value[i] = 0
	}
}

func VerifyWallet(wallet Wallet) bool {
	if len(wallet.PublicKey) != ed25519.PublicKeySize || len(wallet.PrivateKey) != ed25519.PrivateKeySize {
		return false
	}
	if !bytes.Equal(wallet.PrivateKey.Public().(ed25519.PublicKey), wallet.PublicKey) {
		return false
	}
	hash := sha256.Sum256(wallet.PublicKey)
	return wallet.Address == hex.EncodeToString(hash[:20])
}

func SignMessage(wallet Wallet, message []byte) ([]byte, error) {
	if !VerifyWallet(wallet) {
		return nil, fmt.Errorf("invalid wallet")
	}
	return ed25519.Sign(wallet.PrivateKey, message), nil
}

func VerifyMessageSignature(publicKey, message, signature []byte) bool {
	if len(publicKey) != ed25519.PublicKeySize || len(signature) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(ed25519.PublicKey(publicKey), message, signature)
}

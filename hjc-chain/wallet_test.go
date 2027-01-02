package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateWallet(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyWallet(wallet) || wallet.Address == "" {
		t.Fatal("generated wallet is invalid")
	}
}

func TestWalletSignature(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	message := []byte("HJC transfer: 10 HJC")
	signature, err := SignMessage(wallet, message)
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyMessageSignature(wallet.PublicKey, message, signature) {
		t.Fatal("valid signature rejected")
	}
	if VerifyMessageSignature(wallet.PublicKey, []byte("HJC transfer: 100 HJC"), signature) {
		t.Fatal("tampered message accepted")
	}
}

func TestEncryptedWalletRoundTrip(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	password := []byte("a-long-test-password")
	if err := SaveWallet(path, wallet, password); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadWallet(path, password)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Address != wallet.Address ||
		!bytes.Equal(loaded.PublicKey, wallet.PublicKey) ||
		!bytes.Equal(loaded.PrivateKey, wallet.PrivateKey) {
		t.Fatal("loaded wallet does not match original")
	}
}

func TestEncryptedWalletRejectsWrongPassword(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	if err := SaveWallet(path, wallet, []byte("correct-test-password")); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWallet(path, []byte("incorrect-test-password")); err == nil {
		t.Fatal("wrong password accepted")
	}
}

func TestEncryptedWalletDetectsTampering(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	password := []byte("tamper-test-password")
	if err := SaveWallet(path, wallet, password); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)/2] ^= 1
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWallet(path, password); err == nil {
		t.Fatal("tampered wallet accepted")
	}
}

func TestEncryptedWalletFilePermissions(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	if err := SaveWallet(path, wallet, []byte("permissions-test-password")); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("wallet permissions = %04o, want 0600", info.Mode().Perm())
	}
}

func TestEncryptedWalletRejectsShortPassword(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	if err := SaveWallet(path, wallet, []byte("short")); err == nil {
		t.Fatal("short password accepted")
	}
	if _, err := LoadWallet(path, []byte("short")); err == nil {
		t.Fatal("short password accepted for load")
	}
}

func TestEncryptedWalletRejectsLegacyPlaintext(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "legacy-wallet.json")
	plain, err := json.Marshal(wallet)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, plain, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWallet(path, []byte("legacy-test-password")); err == nil {
		t.Fatal("legacy plaintext wallet was accepted")
	}
}

func TestEncryptedWalletRejectsMalformedEnvelope(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	password := []byte("malformed-test-password")
	if err := SaveWallet(path, wallet, password); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var envelope encryptedWalletFile
	if err := json.Unmarshal(original, &envelope); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name   string
		mutate func(*encryptedWalletFile)
	}{
		{"unsupported version", func(e *encryptedWalletFile) { e.Version++ }},
		{"invalid salt", func(e *encryptedWalletFile) { e.Salt = []byte("short") }},
		{"invalid nonce", func(e *encryptedWalletFile) { e.Nonce = []byte("short") }},
		{"truncated ciphertext", func(e *encryptedWalletFile) { e.Ciphertext = []byte{1} }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bad := envelope
			bad.Salt = append([]byte(nil), envelope.Salt...)
			bad.Nonce = append([]byte(nil), envelope.Nonce...)
			bad.Ciphertext = append([]byte(nil), envelope.Ciphertext...)
			tc.mutate(&bad)
			data, err := json.Marshal(bad)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0600); err != nil {
				t.Fatal(err)
			}
			if _, err := LoadWallet(path, password); err == nil {
				t.Fatal("malformed envelope accepted")
			}
		})
	}
}

func TestEncryptedWalletRejectsOversizedFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wallet.json")
	if err := os.WriteFile(path, bytes.Repeat([]byte("x"), maxWalletFileSize+1), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWallet(path, []byte("oversized-test-password")); err == nil {
		t.Fatal("oversized wallet accepted")
	}
}

func TestEncryptedWalletReplacesExistingFile(t *testing.T) {
	first, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	second, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	password := []byte("replace-test-password")
	if err := SaveWallet(path, first, password); err != nil {
		t.Fatal(err)
	}
	if err := SaveWallet(path, second, password); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadWallet(path, password)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Address != second.Address {
		t.Fatal("existing wallet was not replaced atomically")
	}
}

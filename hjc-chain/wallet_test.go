package main

import (
	"bytes"
	"encoding/json"
	"errors"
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


type failingWalletTempFile struct {
	walletTempFile
	failWrite bool
	failClose bool
}

func (f *failingWalletTempFile) Write(data []byte) (int, error) {
	if f.failWrite {
		return 0, errors.New("injected write failure")
	}
	return f.walletTempFile.Write(data)
}

func (f *failingWalletTempFile) Close() error {
	err := f.walletTempFile.Close()
	if f.failClose {
		return errors.New("injected close failure")
	}
	return err
}

type failingWalletDirectory struct {
	walletDirectory
	failSync bool
}

func (d *failingWalletDirectory) Sync() error {
	if d.failSync {
		return errors.New("injected directory sync failure")
	}
	return d.walletDirectory.Sync()
}

func TestSaveWalletFailureHandling(t *testing.T) {
	password := []byte("failure-injection-password")
	for _, failure := range []string{"write", "close", "rename", "directory sync"} {
		t.Run(failure, func(t *testing.T) {
			first, err := GenerateWallet()
			if err != nil {
				t.Fatal(err)
			}
			second, err := GenerateWallet()
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(t.TempDir(), "wallet.json")
			if err := SaveWallet(path, first, password); err != nil {
				t.Fatal(err)
			}

			ops := systemWalletFileOps()
			switch failure {
			case "write", "close":
				createTemp := ops.createTemp
				ops.createTemp = func(dir, pattern string) (walletTempFile, error) {
					file, err := createTemp(dir, pattern)
					if err != nil {
						return nil, err
					}
					return &failingWalletTempFile{
						walletTempFile: file,
						failWrite:      failure == "write",
						failClose:      failure == "close",
					}, nil
				}
			case "rename":
				ops.rename = func(string, string) error {
					return errors.New("injected rename failure")
				}
			case "directory sync":
				openDir := ops.openDir
				ops.openDir = func(path string) (walletDirectory, error) {
					dir, err := openDir(path)
					if err != nil {
						return nil, err
					}
					return &failingWalletDirectory{walletDirectory: dir, failSync: true}, nil
				}
			}

			if err := saveWalletWithFileOps(path, second, password, ops); err == nil {
				t.Fatal("injected filesystem failure was not returned")
			}

			loaded, err := LoadWallet(path, password)
			if err != nil {
				t.Fatalf("wallet is not recoverable after %s failure: %v", failure, err)
			}
			want := first.Address
			if failure == "directory sync" {
				// Rename has already happened; a directory-sync error cannot roll it back.
				want = second.Address
			}
			if loaded.Address != want {
				t.Fatalf("wallet address after %s failure = %q, want %q", failure, loaded.Address, want)
			}
		})
	}
}

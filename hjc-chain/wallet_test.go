package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateWallet(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyWallet(wallet) {
		t.Fatal("wallet verification failed")
	}
	if wallet.Address == "" {
		t.Fatal("wallet address is empty")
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
		t.Fatal("valid signature was rejected")
	}
	if VerifyMessageSignature(wallet.PublicKey, []byte("HJC transfer: 100 HJC"), signature) {
		t.Fatal("tampered message was accepted")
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
		t.Fatal("wrong password was accepted")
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
	data[len(data)-2] ^= 1
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadWallet(path, password); err == nil {
		t.Fatal("tampered wallet file was accepted")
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
		t.Fatalf("wallet file permissions = %04o, want 0600", info.Mode().Perm())
	}
}

func TestEncryptedWalletRejectsShortPassword(t *testing.T) {
	wallet, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "wallet.json")
	if err := SaveWallet(path, wallet, []byte("short")); err == nil {
		t.Fatal("short password was accepted")
	}
}

func TestSignedTransaction(t *testing.T) {
	sender, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	receiver, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := SignTransaction(sender, SignedTransaction{
		From:   sender.Address,
		To:     receiver.Address,
		Amount: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !VerifySignedTransaction(tx) {
		t.Fatal("valid signed transaction was rejected")
	}
	tx.Amount = 100
	if VerifySignedTransaction(tx) {
		t.Fatal("tampered signed transaction was accepted")
	}
}

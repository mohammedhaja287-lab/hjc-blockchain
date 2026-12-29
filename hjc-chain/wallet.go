package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
)

type Wallet struct {
	Address    string
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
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

func SaveWallet(path string, wallet Wallet) error {
	if !VerifyWallet(wallet) {
		return fmt.Errorf("invalid wallet")
	}

	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer file.Close()

	if err := file.Chmod(0600); err != nil {
		return err
	}

	return json.NewEncoder(file).Encode(wallet)
}

func LoadWallet(path string) (Wallet, error) {
	var wallet Wallet

	file, err := os.Open(path)
	if err != nil {
		return wallet, err
	}
	defer file.Close()

	if err := json.NewDecoder(file).Decode(&wallet); err != nil {
		return wallet, err
	}

	if !VerifyWallet(wallet) {
		return Wallet{}, fmt.Errorf("wallet verification failed")
	}

	return wallet, nil
}

func VerifyWallet(wallet Wallet) bool {
	if len(wallet.PublicKey) != ed25519.PublicKeySize {
		return false
	}

	if len(wallet.PrivateKey) != ed25519.PrivateKeySize {
		return false
	}

	if !bytes.Equal(wallet.PrivateKey.Public().(ed25519.PublicKey), wallet.PublicKey) {
		return false
	}

	hash := sha256.Sum256(wallet.PublicKey)
	expectedAddress := hex.EncodeToString(hash[:20])

	return wallet.Address == expectedAddress
}

// SignMessage signs data using the wallet's private key.
func SignMessage(wallet Wallet, message []byte) ([]byte, error) {
	if !VerifyWallet(wallet) {
		return nil, fmt.Errorf("invalid wallet")
	}

	signature := ed25519.Sign(wallet.PrivateKey, message)
	return signature, nil
}

// VerifyMessageSignature checks a signature using the public key.
func VerifyMessageSignature(publicKey, message, signature []byte) bool {
	if len(publicKey) != ed25519.PublicKeySize {
		return false
	}

	if len(signature) != ed25519.SignatureSize {
		return false
	}

	return ed25519.Verify(ed25519.PublicKey(publicKey), message, signature)
}

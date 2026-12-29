package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

type SignedTransaction struct {
	ID        string
	From      string
	To        string
	Amount    int
	Timestamp string
	PublicKey []byte
	Signature []byte
}

type transactionPayload struct {
	From      string
	To        string
	Amount    int
	Timestamp string
}

func SignTransaction(wallet Wallet, tx SignedTransaction) (SignedTransaction, error) {
	if !VerifyWallet(wallet) {
		return SignedTransaction{}, fmt.Errorf("invalid sender wallet")
	}

	if tx.From != wallet.Address {
		return SignedTransaction{}, fmt.Errorf("sender address does not match wallet")
	}

	if tx.To == "" || tx.From == tx.To || tx.Amount <= 0 {
		return SignedTransaction{}, fmt.Errorf("invalid transaction details")
	}

	if tx.Timestamp == "" {
		tx.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}

	payload := transactionPayload{
		From:      tx.From,
		To:        tx.To,
		Amount:    tx.Amount,
		Timestamp: tx.Timestamp,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return SignedTransaction{}, err
	}

	hash := sha256.Sum256(data)
	tx.ID = hex.EncodeToString(hash[:])
	tx.PublicKey = append(ed25519.PublicKey(nil), wallet.PublicKey...)
	tx.Signature = ed25519.Sign(wallet.PrivateKey, data)

	return tx, nil
}

func VerifySignedTransaction(tx SignedTransaction) bool {
	if tx.Amount <= 0 || tx.From == "" || tx.To == "" || tx.From == tx.To {
		return false
	}

	if len(tx.PublicKey) != ed25519.PublicKeySize {
		return false
	}

	if len(tx.Signature) != ed25519.SignatureSize {
		return false
	}

	hash := sha256.Sum256(tx.PublicKey)
	expectedAddress := hex.EncodeToString(hash[:20])

	if tx.From != expectedAddress {
		return false
	}

	payload := transactionPayload{
		From:      tx.From,
		To:        tx.To,
		Amount:    tx.Amount,
		Timestamp: tx.Timestamp,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return false
	}

	hash = sha256.Sum256(data)
	expectedID := hex.EncodeToString(hash[:])

	if tx.ID != expectedID {
		return false
	}

	return ed25519.Verify(ed25519.PublicKey(tx.PublicKey), data, tx.Signature)
}

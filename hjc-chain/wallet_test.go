package main

import "testing"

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

	t.Log("HJC wallet generated successfully")
	t.Log("Wallet address:", wallet.Address)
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

	tamperedMessage := []byte("HJC transfer: 100 HJC")
	if VerifyMessageSignature(wallet.PublicKey, tamperedMessage, signature) {
		t.Fatal("tampered message was accepted")
	}

	t.Log("HJC digital signature verified successfully")
	t.Log("Tampered message correctly rejected")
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

	tx := SignedTransaction{
		From:   sender.Address,
		To:     receiver.Address,
		Amount: 10,
	}

	signedTx, err := SignTransaction(sender, tx)
	if err != nil {
		t.Fatal(err)
	}

	if !VerifySignedTransaction(signedTx) {
		t.Fatal("valid signed transaction was rejected")
	}

	tamperedTx := signedTx
	tamperedTx.Amount = 100

	if VerifySignedTransaction(tamperedTx) {
		t.Fatal("tampered transaction was accepted")
	}

	t.Log("HJC signed transaction verified successfully")
	t.Log("Tampered transaction correctly rejected")
}

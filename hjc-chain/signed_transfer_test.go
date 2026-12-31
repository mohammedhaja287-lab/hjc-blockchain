package main

import (
	"os"
	"testing"
)

func setupSignedTransferTest(t *testing.T) (Wallet, Wallet) {
	t.Helper()

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	oldBalances := balances
	oldTransactions := transactionHistory
	oldSignedTransactions := signedTransactionHistory

	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}

	balances = make(map[string]int)
	transactionHistory = nil
	signedTransactionHistory = nil

	t.Cleanup(func() {
		balances = oldBalances
		transactionHistory = oldTransactions
		signedTransactionHistory = oldSignedTransactions
		_ = os.Chdir(oldDir)
	})

	sender, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}

	receiver, err := GenerateWallet()
	if err != nil {
		t.Fatal(err)
	}

	balances[sender.Address] = 100

	return sender, receiver
}

func makeTestSignedTransfer(t *testing.T, sender, receiver Wallet) SignedTransaction {
	t.Helper()

	tx, err := SignTransaction(sender, SignedTransaction{
		From:   sender.Address,
		To:     receiver.Address,
		Amount: 10,
	})
	if err != nil {
		t.Fatal(err)
	}

	return tx
}

func TestProcessSignedTransfer(t *testing.T) {
	sender, receiver := setupSignedTransferTest(t)
	tx := makeTestSignedTransfer(t, sender, receiver)

	if !processSignedTransaction(tx) {
		t.Fatal("valid signed transfer was rejected")
	}

	if balances[sender.Address] != 90 {
		t.Fatal("sender balance should be 90")
	}

	if balances[receiver.Address] != 10 {
		t.Fatal("receiver balance should be 10")
	}

	if len(signedTransactionHistory) != 1 {
		t.Fatal("signed transaction was not recorded")
	}

	if _, err := os.Stat("transactions.json"); err != nil {
		t.Fatal("transaction state was not saved")
	}
}

func TestRejectTamperedSignedTransfer(t *testing.T) {
	sender, receiver := setupSignedTransferTest(t)
	tx := makeTestSignedTransfer(t, sender, receiver)

	tx.Amount = 50

	if processSignedTransaction(tx) {
		t.Fatal("tampered transfer should be rejected")
	}

	if balances[sender.Address] != 100 {
		t.Fatal("sender balance changed after rejected transfer")
	}

	if balances[receiver.Address] != 0 {
		t.Fatal("receiver balance changed after rejected transfer")
	}

	if len(signedTransactionHistory) != 0 {
		t.Fatal("invalid transaction was recorded")
	}
}

func TestRejectDuplicateSignedTransfer(t *testing.T) {
	sender, receiver := setupSignedTransferTest(t)
	tx := makeTestSignedTransfer(t, sender, receiver)

	if !processSignedTransaction(tx) {
		t.Fatal("first transfer should succeed")
	}

	if processSignedTransaction(tx) {
		t.Fatal("duplicate transfer should be rejected")
	}

	if balances[sender.Address] != 90 {
		t.Fatal("duplicate transfer changed sender balance")
	}

	if balances[receiver.Address] != 10 {
		t.Fatal("duplicate transfer changed receiver balance")
	}

	if len(signedTransactionHistory) != 1 {
		t.Fatal("duplicate transaction was recorded")
	}
}

func TestRejectMismatchedSenderPublicKey(t *testing.T) {
	sender, receiver := setupSignedTransferTest(t)
	tx := makeTestSignedTransfer(t, sender, receiver)
	tx.PublicKey = append([]byte(nil), receiver.PublicKey...)
	if VerifySignedTransaction(tx) {
		t.Fatal("mismatched sender public key should be rejected")
	}
}

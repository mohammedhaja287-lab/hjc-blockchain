package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"
)

func isolatePersistenceTest(t *testing.T) {
	t.Helper()

	oldBalances := balances
	oldTransactions := transactionHistory
	oldSignedTransactions := signedTransactionHistory
	oldBlockchain := blockchain

	t.Chdir(t.TempDir())
	t.Cleanup(func() {
		balances = oldBalances
		transactionHistory = oldTransactions
		signedTransactionHistory = oldSignedTransactions
		blockchain = oldBlockchain
	})
}

func TestSaveAndLoadStateRestoresBlockchain(t *testing.T) {
	isolatePersistenceTest(t)

	genesis := Block{
		Index:     0,
		Timestamp: "2026-12-31T00:00:00Z",
		Data:      "HJC Genesis Block",
		PrevHash:  "0",
	}
	genesis.Hash = calculateHash(genesis)
	blockchain = []Block{genesis, createBlock(genesis, "persisted block")}
	balances = map[string]int{"wallet-a": 75, "wallet-b": 25}
	transactionHistory = []Transaction{{ID: "tx-1", From: "wallet-a", To: "wallet-b", Amount: 25}}
	signedTransactionHistory = nil

	if err := saveState(); err != nil {
		t.Fatalf("saveState() error = %v", err)
	}

	balances = nil
	transactionHistory = nil
	signedTransactionHistory = nil
	blockchain = nil

	if err := loadState(); err != nil {
		t.Fatalf("loadState() error = %v", err)
	}

	if balances["wallet-a"] != 75 || balances["wallet-b"] != 25 {
		t.Fatalf("balances were not restored: %#v", balances)
	}
	if len(transactionHistory) != 1 || transactionHistory[0].ID != "tx-1" {
		t.Fatalf("transactions were not restored: %#v", transactionHistory)
	}
	if len(blockchain) != 2 || !validateBlockchain(blockchain) {
		t.Fatalf("blockchain was not restored correctly: %#v", blockchain)
	}
}

func TestLoadStateRejectsCorruptedBlockchain(t *testing.T) {
	isolatePersistenceTest(t)

	genesis := Block{
		Index:     0,
		Timestamp: "2026-12-31T00:00:00Z",
		Data:      "HJC Genesis Block",
		PrevHash:  "0",
	}
	genesis.Hash = calculateHash(genesis)
	badBlock := createBlock(genesis, "valid at first")
	badBlock.Data = "tampered after hashing"

	state := PersistentState{
		Balances:   map[string]int{"wallet-a": 100},
		Blockchain: []Block{genesis, badBlock},
	}
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile("transactions.json", data, 0600); err != nil {
		t.Fatal(err)
	}

	if err := loadState(); err == nil {
		t.Fatal("loadState() accepted a corrupted blockchain")
	}
}

func TestLoadStateRejectsEmptyFile(t *testing.T) {
	isolatePersistenceTest(t)

	if err := os.WriteFile("transactions.json", nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := loadState(); err == nil {
		t.Fatal("loadState() accepted an empty state file")
	}
}

func TestConcurrentTransactionsSerializePersistence(t *testing.T) {
	isolatePersistenceTest(t)

	const transactionCount = 100
	balances = map[string]int{"wallet-a": transactionCount, "wallet-b": 0}
	transactionHistory = nil
	signedTransactionHistory = nil
	blockchain = nil

	var wg sync.WaitGroup
	failures := make(chan int, transactionCount)
	for i := 0; i < transactionCount; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			tx := Transaction{
				ID:     fmt.Sprintf("concurrent-tx-%d", i),
				From:   "wallet-a",
				To:     "wallet-b",
				Amount: 1,
			}
			if !processTransaction(tx) {
				failures <- i
			}
		}(i)
	}
	wg.Wait()
	close(failures)

	for i := range failures {
		t.Errorf("concurrent transaction %d was rejected", i)
	}

	if balances["wallet-a"] != 0 || balances["wallet-b"] != transactionCount {
		t.Fatalf("unexpected final balances: %#v", balances)
	}
	if len(transactionHistory) != transactionCount {
		t.Fatalf("got %d saved transactions, want %d", len(transactionHistory), transactionCount)
	}
}

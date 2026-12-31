package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestSubmitHJCTransactionCreatesBlock(t *testing.T) {
	originalFile, err := os.ReadFile("transactions.json")
	if err != nil {
		t.Fatal(err)
	}

	fileInfo, err := os.Stat("transactions.json")
	if err != nil {
		t.Fatal(err)
	}

	oldBalances := make(map[string]int)
	for k, v := range balances {
		oldBalances[k] = v
	}
	oldTransactions := append([]Transaction(nil), transactionHistory...)
	oldChain := append([]Block(nil), blockchain...)

	defer func() {
		balances = oldBalances
		transactionHistory = oldTransactions

		blockchainMutex.Lock()
		blockchain = oldChain
		blockchainMutex.Unlock()

		if err := os.WriteFile("transactions.json", originalFile, fileInfo.Mode().Perm()); err != nil {
			t.Errorf("could not restore transactions.json: %v", err)
		}
	}()

	node, err := newHJCNode()
	if err != nil {
		t.Fatal(err)
	}
	defer node.Close()

	from := "HJC-WALLET-001"
	to := "HJC-WALLET-002"

	if balances[from] < 1 {
		from, to = to, from
	}
	if balances[from] < 1 {
		t.Fatal("no wallet has enough balance for the test")
	}

	genesisBlock := Block{
		Index:     0,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Data:      "HJC Genesis Block",
		PrevHash:  "0",
	}
	genesisBlock.Hash = calculateHash(genesisBlock)

	blockchainMutex.Lock()
	blockchain = []Block{genesisBlock}
	blockchainMutex.Unlock()

	previousLength := len(blockchain)

	tx := Transaction{
		ID:        fmt.Sprintf("stage14-test-%d", time.Now().UnixNano()),
		From:      from,
		To:        to,
		Amount:    1,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}

	block, err := submitHJCTransaction(context.Background(), node, tx)
	if err != nil {
		t.Fatal(err)
	}

	if len(blockchain) != previousLength+1 {
		t.Fatal("submission did not append exactly one block")
	}

	if blockchain[len(blockchain)-1].Hash != block.Hash {
		t.Fatal("returned block does not match the local blockchain")
	}

	if !validateBlockchain(blockchain) {
		t.Fatal("blockchain is invalid after transaction submission")
	}

	t.Log("Transaction submitted, block created, saved, and validated")
}

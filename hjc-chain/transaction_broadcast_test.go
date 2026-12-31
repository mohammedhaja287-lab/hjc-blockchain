package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

func TestTransactionSubmissionBroadcastsBlock(t *testing.T) {
	oldFile, err := os.ReadFile("transactions.json")
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat("transactions.json")
	if err != nil {
		t.Fatal(err)
	}

	oldBalances := make(map[string]int)
	for k, v := range balances {
		oldBalances[k] = v
	}
	oldTransactions := append([]Transaction(nil), transactionHistory...)
	blockchainMutex.Lock()
	oldChain := append([]Block(nil), blockchain...)
	blockchainMutex.Unlock()

	defer func() {
		balances = oldBalances
		transactionHistory = oldTransactions
		blockchainMutex.Lock()
		blockchain = oldChain
		blockchainMutex.Unlock()
		if err := os.WriteFile("transactions.json", oldFile, info.Mode()); err != nil {
			t.Errorf("restore transactions.json: %v", err)
		}
	}()

	node1, err := libp2p.New()
	if err != nil {
		t.Fatal(err)
	}
	defer node1.Close()
	node2, err := libp2p.New()
	if err != nil {
		t.Fatal(err)
	}
	defer node2.Close()

	genesis := Block{
		Index:     0,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Data:      "HJC Genesis Block",
		PrevHash:  "0",
	}
	genesis.Hash = calculateHash(genesis)
	blockchainMutex.Lock()
	blockchain = []Block{genesis}
	blockchainMutex.Unlock()

	received := make(chan Block, 1)
	node2.SetStreamHandler(HJCBlockProtocolID, func(stream network.Stream) {
		defer stream.Close()
		var b Block
		if err := json.NewDecoder(stream).Decode(&b); err == nil {
			received <- b
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	addr := peer.AddrInfo{ID: node2.ID(), Addrs: node2.Addrs()}
	if err := node1.Connect(ctx, addr); err != nil {
		t.Fatal(err)
	}

	tx := Transaction{
		ID:        fmt.Sprintf("broadcast-test-%d", time.Now().UnixNano()),
		From:      "HJC-WALLET-001",
		To:        "HJC-WALLET-002",
		Amount:    1,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
	}
	block, err := submitHJCTransaction(ctx, node1, tx)
	if err != nil {
		t.Fatalf("submit transaction: %v", err)
	}
	if !validateBlock(block, genesis) {
		t.Fatal("submitted block failed validation")
	}

	select {
	case got := <-received:
		if got.Hash != block.Hash {
			t.Fatalf("received hash %s, want %s", got.Hash, block.Hash)
		}
	case <-ctx.Done():
		t.Fatal("peer did not receive the submitted block")
	}
}

package main

import (
	"context"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"
)

func TestHJCBlockExchange(t *testing.T) {
	t.Chdir(t.TempDir())

	node1, err := libp2p.New()
	if err != nil {
		t.Fatalf("create sender node: %v", err)
	}
	defer node1.Close()

	node2, err := libp2p.New()
	if err != nil {
		t.Fatalf("create receiver node: %v", err)
	}
	defer node2.Close()

	blockchainMutex.Lock()
	originalChain := blockchain
	originalBalances := balances
	originalTransactions := transactionHistory
	originalSignedTransactions := signedTransactionHistory
	blockchain = nil
	balances = map[string]int{}
	transactionHistory = nil
	signedTransactionHistory = nil
	blockchainMutex.Unlock()
	t.Cleanup(func() {
		blockchainMutex.Lock()
		blockchain = originalChain
		balances = originalBalances
		transactionHistory = originalTransactions
		signedTransactionHistory = originalSignedTransactions
		blockchainMutex.Unlock()
	})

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

	registerHJCBlockHandler(node2)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := node1.Connect(ctx, peer.AddrInfo{
		ID:    node2.ID(),
		Addrs: node2.Addrs(),
	}); err != nil {
		t.Fatalf("connect nodes: %v", err)
	}

	block := createBlock(genesis, "HJC Network Test Block")
	if err := sendHJCBlock(ctx, node1, node2.ID(), block); err != nil {
		t.Fatalf("send block: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		blockchainMutex.Lock()
		received := len(blockchain) == 2 && blockchain[1].Hash == block.Hash
		blockchainMutex.Unlock()
		if received {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}

	blockchainMutex.Lock()
	defer blockchainMutex.Unlock()
	if len(blockchain) != 2 {
		t.Fatalf("expected 2 blocks, got %d", len(blockchain))
	}
	if blockchain[1].Hash != block.Hash {
		t.Fatal("received block hash does not match")
	}
	if !validateBlockchain(blockchain) {
		t.Fatal("received blockchain is invalid")
	}
}

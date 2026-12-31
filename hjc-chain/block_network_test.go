package main

import (
	"context"
	"testing"
	"time"

	libp2p "github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"
)

func TestHJCBlockExchange(t *testing.T) {
	node1, err := libp2p.New()
	if err != nil {
		defer node1.Close()

		node2, err := libp2p.New()
		if err != nil {
			defer node2.Close()

			originalChain := blockchain
			defer func() {
				blockchain = originalChain
			}()

			genesis := Block{
				Index:     0,
				Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
				Data:      "HJC Genesis Block",
				PrevHash:  "0",
			}
			genesis.Hash = calculateHash(genesis)
			blockchain = []Block{genesis}

			registerHJCBlockHandler(node2)

			addrInfo := peer.AddrInfo{
				ID:    node2.ID(),
				Addrs: node2.Addrs(),
			}

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()

			if err := node1.Connect(ctx, addrInfo); err != nil {

				block := Block{
					Index:     1,
					Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
					Data:      "HJC Network Test Block",
					PrevHash:  genesis.Hash,
				}
				block.Hash = calculateHash(block)

				broadcastHJCBlock(ctx, node1, block)

				deadline := time.Now().Add(3 * time.Second)
				for len(blockchain) != 2 && time.Now().Before(deadline) {
					time.Sleep(20 * time.Millisecond)
				}

				if len(blockchain) != 2 {
					t.Fatalf("Expected 2 blocks, got %d", len(blockchain))
				}

				if blockchain[1].Hash != block.Hash {
					t.Fatal("Received block hash does not match")
				}

				if !validateBlockchain(blockchain) {
					t.Fatal("Received blockchain is invalid")
				}

				t.Log("HJC block successfully transmitted and validated")
			}
		}
	}
}

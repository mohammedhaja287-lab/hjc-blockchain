//go:build ignore

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

const HJCBlockProtocolID = "/hjc/block/1.0.0"

var blockchainMutex sync.Mutex

func registerHJCBlockHandler(node host.Host) {
	node.SetStreamHandler(HJCBlockProtocolID, func(stream network.Stream) {
		defer stream.Close()

		var block Block

		if err := json.NewDecoder(bufio.NewReader(stream)).Decode(&block); err != nil {
			fmt.Println("HJC block receive error:", err)
			return
		}

		blockchainMutex.Lock()
		defer blockchainMutex.Unlock()

		if len(blockchain) == 0 {
			fmt.Println("HJC block rejected: local blockchain is empty")
			return
		}

		lastBlock := blockchain[len(blockchain)-1]

		if !validateBlock(block, lastBlock) {
			fmt.Println("HJC block rejected: validation failed")
			return
		}

		blockchain = append(blockchain, block)

		if err := saveState(); err != nil {
			blockchain = blockchain[:len(blockchain)-1]
			fmt.Println("HJC block save failed:", err)
			return
		}

		fmt.Println("HJC block received, validated and saved:", block.Index)
	})
}

func commitAndBroadcastHJCBlock(ctx context.Context, node host.Host, data string) (Block, error) {
	blockchainMutex.Lock()
	if len(blockchain) == 0 {
		blockchainMutex.Unlock()
		return Block{}, fmt.Errorf("blockchain is empty")
	}
	previous := blockchain[len(blockchain)-1]
	block := createBlock(previous, data)
	if !validateBlock(block, previous) {
		blockchainMutex.Unlock()
		return Block{}, fmt.Errorf("new block failed validation")
	}
	blockchain = append(blockchain, block)
	if err := saveState(); err != nil {
		blockchain = blockchain[:len(blockchain)-1]
		blockchainMutex.Unlock()
		return Block{}, fmt.Errorf("save block: %w", err)
	}
	blockchainMutex.Unlock()
	broadcastHJCBlock(ctx, node, block)
	return block, nil
}

func sendHJCBlock(ctx context.Context, node host.Host, target peer.ID, block Block) error {
	stream, err := node.NewStream(ctx, target, HJCBlockProtocolID)
	if err != nil {
		return fmt.Errorf("failed to open HJC block stream: %w", err)
	}
	defer stream.Close()

	if err := json.NewEncoder(stream).Encode(block); err != nil {
		return fmt.Errorf("failed to send HJC block: %w", err)
	}

	return nil
}

func broadcastHJCBlock(ctx context.Context, node host.Host, block Block) {
	for _, target := range node.Network().Peers() {
		if err := sendHJCBlock(ctx, node, target, block); err != nil {
			fmt.Println("HJC block broadcast failed to", target, ":", err)
			continue
		}

		fmt.Println("HJC block broadcast successfully to:", target)
	}
}

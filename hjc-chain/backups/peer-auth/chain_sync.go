//go:build ignore

package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
)

const HJCChainSyncProtocolID = "/hjc/chain-sync/1.0.0"

const HJCChainSyncBatchSize = 100

type HJCChainSyncRequest struct {
	StartIndex int
	MaxBlocks  int
}

type HJCChainSyncResponse struct {
	GenesisHash string
	LatestIndex int
	Blocks      []Block
	Error       string
}

func registerHJCChainSyncHandler(node host.Host) {
	node.SetStreamHandler(HJCChainSyncProtocolID, func(stream network.Stream) {
		defer stream.Close()

		var request HJCChainSyncRequest

		if err := json.NewDecoder(stream).Decode(&request); err != nil {
			fmt.Println("HJC chain sync request error:", err)
			return
		}

		if request.StartIndex < 0 {
			request.StartIndex = 0
		}

		if request.MaxBlocks <= 0 || request.MaxBlocks > HJCChainSyncBatchSize {
			request.MaxBlocks = HJCChainSyncBatchSize
		}

		blockchainMutex.Lock()

		response := HJCChainSyncResponse{}

		if len(blockchain) == 0 {
			response.Error = "local blockchain is empty"
		} else if request.StartIndex > len(blockchain) {
			response.Error = "requested block index is beyond local chain"
		} else {
			response.GenesisHash = blockchain[0].Hash
			response.LatestIndex = len(blockchain) - 1

			endIndex := request.StartIndex + request.MaxBlocks
			if endIndex > len(blockchain) {
				endIndex = len(blockchain)
			}

			response.Blocks = append(
				[]Block(nil),
				blockchain[request.StartIndex:endIndex]...,
			)
		}

		blockchainMutex.Unlock()

		if err := json.NewEncoder(stream).Encode(response); err != nil {
			fmt.Println("HJC chain sync response error:", err)
			return
		}

		fmt.Println("HJC chain sync response sent")
	})
}

func requestHJCChainSync(
	ctx context.Context,
	node host.Host,
	remotePeer peer.ID,
	startIndex int,
) (HJCChainSyncResponse, error) {
	stream, err := node.NewStream(ctx, remotePeer, HJCChainSyncProtocolID)
	if err != nil {
		return HJCChainSyncResponse{}, fmt.Errorf("open chain sync stream: %w", err)
	}
	defer stream.Close()

	request := HJCChainSyncRequest{
		StartIndex: startIndex,
		MaxBlocks:  HJCChainSyncBatchSize,
	}

	if err := json.NewEncoder(stream).Encode(request); err != nil {
		return HJCChainSyncResponse{}, fmt.Errorf("send chain sync request: %w", err)
	}

	var response HJCChainSyncResponse

	if err := json.NewDecoder(stream).Decode(&response); err != nil {
		return HJCChainSyncResponse{}, fmt.Errorf("read chain sync response: %w", err)
	}

	if response.Error != "" {
		return response, fmt.Errorf("remote chain sync error: %s", response.Error)
	}

	return response, nil
}

func syncHJCChainFromPeer(
	ctx context.Context,
	node host.Host,
	remotePeer peer.ID,
) error {
	for {
		blockchainMutex.Lock()

		if len(blockchain) == 0 {
			blockchainMutex.Unlock()
			return fmt.Errorf("local blockchain is empty")
		}

		startIndex := len(blockchain)
		genesisHash := blockchain[0].Hash
		blockchainMutex.Unlock()

		response, err := requestHJCChainSync(
			ctx,
			node,
			remotePeer,
			startIndex,
		)
		if err != nil {
			return err
		}

		if response.GenesisHash != genesisHash {
			return fmt.Errorf("peer has a different genesis block")
		}

		if response.LatestIndex < startIndex {
			return nil
		}
		if len(response.Blocks) > HJCChainSyncBatchSize {
			return fmt.Errorf("peer returned too many blocks")
		}

		if startIndex+len(response.Blocks)-1 > response.LatestIndex {
			return fmt.Errorf("peer returned blocks beyond its latest index")
		}

		if len(response.Blocks) == 0 {
			return fmt.Errorf("peer returned no blocks while blocks are missing")
		}

		blockchainMutex.Lock()

		if len(blockchain) != startIndex {
			blockchainMutex.Unlock()
			return fmt.Errorf("local blockchain changed during synchronization")
		}

		candidate := append([]Block(nil), blockchain...)

		for _, block := range response.Blocks {
			previousBlock := candidate[len(candidate)-1]

			if !validateBlock(block, previousBlock) {
				blockchainMutex.Unlock()
				return fmt.Errorf("invalid block received at index %d", block.Index)
			}

			candidate = append(candidate, block)
		}

		previousBlockchain := blockchain
		blockchain = candidate

		if err := saveState(); err != nil {
			blockchain = previousBlockchain
			blockchainMutex.Unlock()
			return fmt.Errorf("save synchronized blockchain: %w", err)
		}

		blockchainMutex.Unlock()
	}
}

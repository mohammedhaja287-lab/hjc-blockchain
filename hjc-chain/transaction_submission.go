package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/libp2p/go-libp2p/core/host"
)

var submissionMutex sync.Mutex

func submitHJCTransaction(ctx context.Context, node host.Host, tx Transaction) (Block, error) {
	submissionMutex.Lock()
	defer submissionMutex.Unlock()

	if tx.ID == "" {
		tx.ID = generateTransactionID(tx)
	}
	if !processTransaction(tx) {
		return Block{}, fmt.Errorf("transaction rejected")
	}

	blockchainMutex.Lock()
	var committedTx Transaction
	found := false
	for _, savedTx := range transactionHistory {
		if savedTx.ID == tx.ID {
			committedTx = savedTx
			found = true
			break
		}
	}
	blockchainMutex.Unlock()
	if !found {
		return Block{}, fmt.Errorf("submitted transaction was not found in history")
	}
	data, err := json.Marshal(committedTx)
	if err != nil {
		return Block{}, fmt.Errorf("encode transaction: %w", err)
	}
	return commitAndBroadcastHJCBlock(ctx, node, string(data))
}

func submitHJCSignedTransaction(ctx context.Context, node host.Host, tx SignedTransaction) (Block, error) {
	submissionMutex.Lock()
	defer submissionMutex.Unlock()

	if !processSignedTransaction(tx) {
		return Block{}, fmt.Errorf("signed transaction rejected")
	}

	blockchainMutex.Lock()
	var committedTx SignedTransaction
	found := false
	for _, savedTx := range signedTransactionHistory {
		if savedTx.ID == tx.ID {
			committedTx = savedTx
			found = true
			break
		}
	}
	blockchainMutex.Unlock()
	if !found {
		return Block{}, fmt.Errorf("submitted signed transaction was not found in history")
	}
	data, err := json.Marshal(committedTx)
	if err != nil {
		return Block{}, fmt.Errorf("encode signed transaction: %w", err)
	}
	return commitAndBroadcastHJCBlock(ctx, node, string(data))
}

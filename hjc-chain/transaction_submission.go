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

	if !processTransaction(tx) {
		return Block{}, fmt.Errorf("transaction rejected")
	}
	if len(transactionHistory) == 0 {
		return Block{}, fmt.Errorf("transaction history is empty")
	}

	committedTx := transactionHistory[len(transactionHistory)-1]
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
	if len(signedTransactionHistory) == 0 {
		return Block{}, fmt.Errorf("signed transaction history is empty")
	}

	committedTx := signedTransactionHistory[len(signedTransactionHistory)-1]
	data, err := json.Marshal(committedTx)
	if err != nil {
		return Block{}, fmt.Errorf("encode signed transaction: %w", err)
	}
	return commitAndBroadcastHJCBlock(ctx, node, string(data))
}

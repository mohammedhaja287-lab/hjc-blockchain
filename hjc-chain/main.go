package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"time"
)

const (
	CoinName   = "HJC"
	CoinSymbol = "HJC"
	MaxSupply  = 21_000_000
)

type Transaction struct {
	ID        string
	From      string
	To        string
	Amount    int
	Timestamp string
}

type Block struct {
	Index     int
	Timestamp string
	Data      string
	PrevHash  string
	Hash      string
}

var blockchain []Block

type PersistentState struct {
	Balances           map[string]int
	Transactions       []Transaction
	SignedTransactions []SignedTransaction
	Blockchain         []Block
}

var transactionHistory []Transaction
var signedTransactionHistory []SignedTransaction

var balances = map[string]int{
	"HJC-WALLET-001": 1000,
	"HJC-WALLET-002": 500,
}

func calculateHash(block Block) string {
	record := fmt.Sprintf(
		"%d%s%s%s",
		block.Index,
		block.Timestamp,
		block.Data,
		block.PrevHash,
	)

	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

func createBlock(oldBlock Block, data string) Block {
	newBlock := Block{
		Index:     oldBlock.Index + 1,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Data:      data,
		PrevHash:  oldBlock.Hash,
	}

	newBlock.Hash = calculateHash(newBlock)
	return newBlock
}

func validateBlock(block Block, previousBlock Block) bool {
	if block.Index != previousBlock.Index+1 {
		return false
	}

	if block.PrevHash != previousBlock.Hash {
		return false
	}

	return block.Hash == calculateHash(block)
}

func generateTransactionID(tx Transaction) string {
	record := fmt.Sprintf(
		"%s%s%d%s",
		tx.From,
		tx.To,
		tx.Amount,
		time.Now().UTC().Format(time.RFC3339Nano),
	)

	hash := sha256.Sum256([]byte(record))
	return hex.EncodeToString(hash[:])
}

func saveState() error {
	state := PersistentState{
		Balances:           balances,
		Transactions:       transactionHistory,
		SignedTransactions: signedTransactionHistory,
		Blockchain:         blockchain,
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	const tempPath = "transactions.json.tmp"
	file, err := os.OpenFile(tempPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer os.Remove(tempPath)

	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(tempPath, "transactions.json")
}

func loadState() error {
	data, err := os.ReadFile("transactions.json")

	if os.IsNotExist(err) {
		return nil
	}

	if err != nil {
		return err
	}

	if len(data) == 0 {
		return fmt.Errorf("saved HJC state is empty")
	}

	var state PersistentState

	if err := json.Unmarshal(data, &state); err == nil && state.Balances != nil {
		if state.Blockchain != nil && len(state.Blockchain) > 0 && !validateBlockchain(state.Blockchain) {
			return fmt.Errorf("saved HJC blockchain failed validation")
		}
		for address, balance := range state.Balances {
			if address == "" || balance < 0 {
				return fmt.Errorf("invalid saved balance for wallet %q", address)
			}
		}

		balances = state.Balances
		transactionHistory = state.Transactions
		signedTransactionHistory = state.SignedTransactions
		blockchain = state.Blockchain
		return nil
	}

	// Support an older transaction-history-only JSON file.
	var oldHistory []Transaction

	if err := json.Unmarshal(data, &oldHistory); err != nil {
		return fmt.Errorf("cannot read saved HJC data: %w", err)
	}

	restored := map[string]int{
		"HJC-WALLET-001": 1000,
		"HJC-WALLET-002": 500,
	}

	for _, tx := range oldHistory {
		if tx.Amount <= 0 || tx.From == tx.To {
			return fmt.Errorf("invalid saved transaction: %s", tx.ID)
		}

		if restored[tx.From] < tx.Amount {
			return fmt.Errorf("insufficient saved balance: %s", tx.From)
		}

		restored[tx.From] -= tx.Amount
		restored[tx.To] += tx.Amount
	}

	balances = restored
	transactionHistory = oldHistory

	return saveState()
}

func processTransaction(tx Transaction) bool {
	blockchainMutex.Lock()
	defer blockchainMutex.Unlock()

	if tx.Amount <= 0 || tx.From == tx.To {
		return false
	}

	if balances[tx.From] < tx.Amount {
		return false
	}

	if tx.ID == "" {
		tx.ID = generateTransactionID(tx)
	}

	if tx.Timestamp == "" {
		tx.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}

	balances[tx.From] -= tx.Amount
	balances[tx.To] += tx.Amount

	transactionHistory = append(transactionHistory, tx)

	if err := saveState(); err != nil {
		balances[tx.From] += tx.Amount
		balances[tx.To] -= tx.Amount
		transactionHistory = transactionHistory[:len(transactionHistory)-1]

		fmt.Println("Storage error:", err)
		return false
	}

	return true
}

func processSignedTransaction(tx SignedTransaction) bool {
	if !VerifySignedTransaction(tx) {
		fmt.Println("Rejected: invalid signed transaction")
		return false
	}

	blockchainMutex.Lock()
	defer blockchainMutex.Unlock()

	for _, existing := range signedTransactionHistory {
		if existing.ID == tx.ID {
			fmt.Println("Rejected: duplicate transaction")
			return false
		}
	}

	if balances[tx.From] < tx.Amount {
		fmt.Println("Rejected: insufficient balance")
		return false
	}

	oldFromBalance := balances[tx.From]
	oldToBalance := balances[tx.To]

	balances[tx.From] -= tx.Amount
	balances[tx.To] += tx.Amount
	signedTransactionHistory = append(signedTransactionHistory, tx)

	if err := saveState(); err != nil {
		balances[tx.From] = oldFromBalance
		balances[tx.To] = oldToBalance
		signedTransactionHistory = signedTransactionHistory[:len(signedTransactionHistory)-1]
		fmt.Println("Storage error:", err)
		return false
	}

	return true
}

func main() {
	if err := loadState(); err != nil {
		fmt.Println("HJC storage error:", err)
		return
	}

	genesisBlock := Block{
		Index:     0,
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Data:      "HJC Genesis Block",
		PrevHash:  "0",
	}

	genesisBlock.Hash = calculateHash(genesisBlock)

	secondBlock := createBlock(
		genesisBlock,
		"Welcome to HJC Network",
	)

	fmt.Println("===== HJC BLOCKCHAIN =====")
	fmt.Println("Coin:", CoinName)
	fmt.Println("Symbol:", CoinSymbol)
	fmt.Println("Maximum Supply:", MaxSupply)
	fmt.Printf("%+v\n", genesisBlock)
	fmt.Printf("%+v\n", secondBlock)

	fmt.Println("\n===== HJC TRANSACTION TEST =====")

	if len(transactionHistory) == 0 {
		tx := Transaction{
			From:      "HJC-WALLET-001",
			To:        "HJC-WALLET-002",
			Amount:    100,
			Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		}
		tx.ID = generateTransactionID(tx)

		if processTransaction(tx) {
			fmt.Println("Transaction successful!")
			fmt.Println("Transaction ID:", tx.ID)
			fmt.Println("Timestamp:", tx.Timestamp)
		} else {
			fmt.Println("Transaction failed!")
		}
	} else {
		fmt.Println("Previous transactions restored. Demo transfer skipped.")
	}

	fmt.Println("\n===== HJC SECURITY TESTS =====")

	tests := []Transaction{
		{From: "HJC-WALLET-001", To: "HJC-WALLET-002", Amount: 10000},
		{From: "HJC-WALLET-001", To: "HJC-WALLET-002", Amount: 0},
		{From: "HJC-WALLET-001", To: "HJC-WALLET-002", Amount: -50},
	}

	for i, test := range tests {
		if processTransaction(test) {
			fmt.Println("Test", i+1, "FAILED")
		} else {
			fmt.Println("Test", i+1, "PASSED: invalid transfer rejected")
		}
	}

	fmt.Println("\n===== HJC WALLET BALANCES =====")
	fmt.Println("Wallet 001:", balances["HJC-WALLET-001"], CoinSymbol)
	fmt.Println("Wallet 002:", balances["HJC-WALLET-002"], CoinSymbol)

	fmt.Println("\n===== HJC TRANSACTION HISTORY =====")

	for i, tx := range transactionHistory {
		fmt.Println("Transaction:", i+1)
		fmt.Println("ID:", tx.ID)
		fmt.Println("From:", tx.From)
		fmt.Println("To:", tx.To)
		fmt.Println("Amount:", tx.Amount, CoinSymbol)
		fmt.Println("Timestamp:", tx.Timestamp)
		fmt.Println("----------------")
	}

	fmt.Println("\nHJC state saved in transactions.json")
}

func validateBlockchain(blockchain []Block) bool {
	if len(blockchain) == 0 {
		return false
	}
	if blockchain[0].Index != 0 {
		return false
	}
	if blockchain[0].Hash != calculateHash(blockchain[0]) {
		return false
	}
	for i := 1; i < len(blockchain); i++ {
		if !validateBlock(blockchain[i], blockchain[i-1]) {
			return false
		}
	}
	return true
}

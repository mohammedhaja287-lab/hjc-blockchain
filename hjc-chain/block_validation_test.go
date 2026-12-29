package main

import "testing"

func TestValidateBlock(t *testing.T) {
	previous := Block{
		Index:     0,
		Timestamp: "2026-12-29T00:00:00Z",
		Data:      "HJC Genesis Block",
		PrevHash:  "0",
	}
	previous.Hash = calculateHash(previous)

	valid := createBlock(previous, "Welcome to HJC Network")

	if !validateBlock(valid, previous) {
		t.Fatal("Valid block was rejected")
	}

	tampered := valid
	tampered.Data = "Tampered data"

	if validateBlock(tampered, previous) {
		t.Fatal("Tampered block was accepted")
	}

	wrongPrevious := valid
	wrongPrevious.PrevHash = "incorrect-hash"
	wrongPrevious.Hash = calculateHash(wrongPrevious)

	if validateBlock(wrongPrevious, previous) {
		t.Fatal("Incorrect previous hash was accepted")
	}

	wrongIndex := valid
	wrongIndex.Index++
	wrongIndex.Hash = calculateHash(wrongIndex)

	if validateBlock(wrongIndex, previous) {
		t.Fatal("Incorrect block index was accepted")
	}
}
